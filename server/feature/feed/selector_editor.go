package feed

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/fujidaiti/paperdoll/server/feature/user"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mmcdole/gofeed"
	"golang.org/x/net/html"
)

// A selector editor is a temporary editor on the server in which a user edits
// the extraction rules of an unstructured feed. It holds the simplified page
// of the feed, the marks of the user, and the rules generated from them. The
// client sends all marks with each update, and the server generates the rules
// again and returns what they find, so that the client never runs rules. An
// editor belongs to the user who opened it, and expires 48 hours after it
// opens, so that rules built on a stale layout of the page are not saved.

var (
	ErrEditorNotFound = errors.New("selector editor not found")
	ErrEditorExpired  = errors.New("selector editor expired")
	ErrInvalidMarks   = errors.New("invalid marks")
	ErrNoSelectors    = errors.New("no selectors")
)

// MarkedPostIDs is a marked post by node IDs (see SimplifyPage): the ID of
// the box under "box", and the ID of the node of each marked field
// under the name of the field.
type MarkedPostIDs map[string]int

// Marks are the marks of a user in a selector editor: the posts that the user
// marked, the host and path of each link that the user excluded, and the node
// ID of each node that the user excluded with its subtree (see
// generateRules).
type Marks struct {
	MarkedPosts   []MarkedPostIDs `json:"marked_posts"`
	ExcludedLinks []string        `json:"excluded_links"`
	ExcludedNodes []int           `json:"excluded_nodes"`
}

// FoundPost is a post that the rules of an editor find: the node IDs of
// the post and of its fields, as in MarkedPostIDs, and the field values.
type FoundPost struct {
	IDs    MarkedPostIDs
	Values ExtractedPost
}

func (p FoundPost) MarshalJSON() ([]byte, error) {
	j := map[string]any{"values": p.Values}
	for k, id := range p.IDs {
		j[k] = id
	}
	return json.Marshal(j)
}

func (p *FoundPost) UnmarshalJSON(data []byte) error {
	var j map[string]json.RawMessage
	if err := json.Unmarshal(data, &j); err != nil {
		return err
	}
	p.IDs, p.Values = MarkedPostIDs{}, nil
	for k, v := range j {
		if k == "values" {
			if err := json.Unmarshal(v, &p.Values); err != nil {
				return err
			}
			continue
		}
		var id int
		if err := json.Unmarshal(v, &id); err != nil {
			return fmt.Errorf("the node ID of %q: %w", k, err)
		}
		p.IDs[k] = id
	}
	return nil
}

// ExcludedPost is a node that would be a post if its link were not excluded,
// with the excluded link that excludes it.
type ExcludedPost struct {
	Box  int    `json:"box"`
	Link string `json:"link"`
}

// EditorState is what the rules of an editor find on its page: the
// found posts and the excluded posts in document order, and the posts that
// ExtractPosts extracts, which the polling job will save.
type EditorState struct {
	FoundPosts    []FoundPost     `json:"found_posts"`
	ExcludedPosts []ExcludedPost  `json:"excluded_posts"`
	Preview       []ExtractedPost `json:"preview"`
}

// SelectorEditor is a selector editor as the client sees it: its page with
// node IDs, the marks, and what the rules generated from them find.
type SelectorEditor struct {
	ID        int       `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
	Page      string    `json:"page"`
	Marks
	EditorState
}

// parseEditorPage parses page, a simplified page with node IDs (see
// SimplifyPage). It fails when the data-id of an element differs from the
// position of the element, so that an ID never resolves to a node other than
// the one that it was given to.
func parseEditorPage(page string) (*html.Node, *pageIndex, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return nil, nil, err
	}
	t := newPageIndex(pageBody(doc))
	for i, n := range t.nodes {
		if n.Type == html.ElementNode && attr(n, "data-id") != strconv.Itoa(i) {
			return nil, nil, fmt.Errorf("node %d has the data-id %q", i, attr(n, "data-id"))
		}
	}
	return doc, t, nil
}

// resolveMarks turns marks, which the client sends as node IDs, into the input
// of generateRules: the marked posts as nodes of t, and the excluded links and
// the excluded nodes as sets. The marks come from the client, so it rejects
// with ErrInvalidMarks any marks that cannot describe posts on this page, such
// as an ID that is not on the page, a field outside its post, or a post whose
// link is excluded. As a result, generateRules can rely on its input.
//
// An excluded node takes priority over the other marks. Marked posts and
// fields in an excluded subtree are left out of the result, and so is a post
// that loses its title or link this way. This is not an error: the stored
// marks still keep those posts, so that they come back when the user removes
// the exclusion.
func (t *pageIndex) resolveMarks(marks Marks) ([]markedPost, map[string]bool, map[*html.Node]bool, error) {
	nodeOf := func(id int) (*html.Node, error) {
		if id < 0 || id >= len(t.nodes) {
			return nil, fmt.Errorf("%w: no node %d", ErrInvalidMarks, id)
		}
		return t.nodes[id], nil
	}
	excludedNodes := map[*html.Node]bool{}
	for _, id := range marks.ExcludedNodes {
		n, err := nodeOf(id)
		if err != nil {
			return nil, nil, nil, err
		}
		if n == t.body || n.Type != html.ElementNode {
			return nil, nil, nil, fmt.Errorf("%w: node %d cannot be excluded", ErrInvalidMarks, id)
		}
		excludedNodes[n] = true
	}
	isExcluded := func(n *html.Node) bool {
		for e := range excludedNodes {
			if t.contains(e, n) {
				return true
			}
		}
		return false
	}
	excluded := map[string]bool{}
	for _, l := range marks.ExcludedLinks {
		excluded[l] = true
	}
	var posts []markedPost
	for _, ids := range marks.MarkedPosts {
		box, ok := ids["box"]
		if !ok {
			return nil, nil, nil, fmt.Errorf("%w: a post has no box", ErrInvalidMarks)
		}
		post, err := nodeOf(box)
		if err != nil {
			return nil, nil, nil, err
		}
		if post == t.body || post.Type != html.ElementNode {
			return nil, nil, nil, fmt.Errorf("%w: node %d cannot be a post", ErrInvalidMarks, box)
		}
		p := markedPost{box: post, fields: make(map[PostField]*html.Node)}
		for k, id := range ids {
			f := PostField(k)
			switch f {
			case "box":
				continue
			case PostTitle, PostBody, PostLink, PostThumbnail, PostPubDate:
			default:
				return nil, nil, nil, fmt.Errorf("%w: unknown field %q", ErrInvalidMarks, k)
			}
			n, err := nodeOf(id)
			if err != nil {
				return nil, nil, nil, err
			}
			if !t.contains(post, n) || !f.accepts(n) {
				return nil, nil, nil, fmt.Errorf("%w: node %d cannot be the %s of post %d", ErrInvalidMarks, id, f, box)
			}
			p.fields[f] = n
		}
		if p.fields[PostTitle] == nil || p.fields[PostLink] == nil {
			return nil, nil, nil, fmt.Errorf("%w: post %d has no title or link", ErrInvalidMarks, box)
		}
		if isExcluded(post) {
			continue
		}
		maps.DeleteFunc(p.fields, func(_ PostField, n *html.Node) bool { return isExcluded(n) })
		if p.fields[PostTitle] == nil || p.fields[PostLink] == nil {
			continue
		}
		u, err := url.Parse(linkOf(p.fields[PostLink]))
		if err == nil && excluded[u.Host+u.Path] {
			return nil, nil, nil, fmt.Errorf("%w: the link of post %d is excluded", ErrInvalidMarks, box)
		}
		posts = append(posts, p)
	}
	return posts, excluded, excludedNodes, nil
}

// editorState returns what rules find in doc, the page of t. A node that
// several selectors find takes its fields from the first one.
func (t *pageIndex) editorState(doc *html.Node, rules ExtractionRules) EditorState {
	s := EditorState{FoundPosts: []FoundPost{}, ExcludedPosts: []ExcludedPost{}}
	found := map[*html.Node]bool{}
	excluded := map[*html.Node]bool{}
	skip := rules.excludedNodes(t.body)
	excludedLinks := rules.excludedLinks()
	for i := range rules.Selectors {
		m := &rules.Selectors[i]
		for _, n := range m.candidates(t.body, skip) {
			if l, ok := m.excludedLink(n, excludedLinks, skip); ok {
				if !excluded[n] {
					excluded[n] = true
					s.ExcludedPosts = append(
						s.ExcludedPosts,
						ExcludedPost{Box: t.index[n], Link: l},
					)
				}
				continue
			}
			if found[n] {
				continue
			}
			found[n] = true
			p := FoundPost{IDs: MarkedPostIDs{"box": t.index[n]}, Values: make(ExtractedPost)}
			for f := range m.Fields() {
				if v := m.resolveField(n, f, skip); v != nil {
					p.IDs[string(f)] = t.index[v]
					if val, ok := f.valueOf(v); ok {
						p.Values[f] = val
					}
				}
			}
			s.FoundPosts = append(s.FoundPosts, p)
		}
	}
	slices.SortFunc(s.FoundPosts, func(a, b FoundPost) int { return a.IDs["box"] - b.IDs["box"] })
	slices.SortFunc(s.ExcludedPosts, func(a, b ExcludedPost) int { return a.Box - b.Box })
	s.Preview = ExtractPosts(doc, rules)
	if s.Preview == nil {
		s.Preview = []ExtractedPost{}
	}
	return s
}

// idsOf returns posts by node IDs.
func (t *pageIndex) idsOf(posts []markedPost) []MarkedPostIDs {
	ids := []MarkedPostIDs{}
	for _, p := range posts {
		j := MarkedPostIDs{"box": t.index[p.box]}
		for f, n := range p.fields {
			j[string(f)] = t.index[n]
		}
		ids = append(ids, j)
	}
	return ids
}

// OpenSelectorEditor opens a new selector editor of the unstructured feed
// feedID for the user uid. It fetches the page of the feed, and marks the
// posts that a user would mark to get the posts that the saved rules of the
// feed find (see marksFor), since the saved rules do not keep the marks of the
// user. The excluded links start as the excluded links of the saved rules,
// and the excluded nodes as the nodes that their paths select on the new page.
// A path that selects no node is dropped.
func (s *Service) OpenSelectorEditor(ctx context.Context, uid user.UserID, feedID int) (SelectorEditor, error) {
	var fu string
	var saved sql.NullString
	var unstructured bool
	err := s.DB.QueryRowContext(ctx, `
		SELECT url, extraction_rules, (url = site_url) IS TRUE FROM feeds WHERE id = $1;
	`, feedID).Scan(&fu, &saved, &unstructured)
	if errors.Is(err, sql.ErrNoRows) {
		return SelectorEditor{}, ErrFeedNotFound
	} else if err != nil {
		return SelectorEditor{}, err
	}
	if !unstructured {
		return SelectorEditor{}, ErrNotUnstructured
	}
	var rules ExtractionRules
	if saved.Valid {
		if err := json.Unmarshal([]byte(saved.String), &rules); err != nil {
			return SelectorEditor{}, err
		}
	}
	u, err := url.Parse(fu)
	if err != nil {
		return SelectorEditor{}, err
	}
	raw, _, err := s.fetch(ctx, *u)
	if err != nil {
		return SelectorEditor{}, err
	}
	page, err := SimplifyPage(raw, fu)
	if err != nil {
		return SelectorEditor{}, err
	}
	doc, t, err := parseEditorPage(page)
	if err != nil {
		return SelectorEditor{}, err
	}

	excluded := rules.excludedLinks()
	excludedNodes := rules.excludedNodes(t.body)
	posts, generated := t.marksFor(t.markFoundPosts(rules), excluded, excludedNodes)
	e := SelectorEditor{
		Page:          page,
		MarkedPosts:   t.idsOf(posts),
		ExcludedLinks: slices.Sorted(maps.Keys(excluded)),
		ExcludedNodes: []int{},
	}
	if e.ExcludedLinks == nil {
		e.ExcludedLinks = []string{}
	}
	for n := range excludedNodes {
		e.ExcludedNodes = append(e.ExcludedNodes, t.index[n])
	}
	slices.Sort(e.ExcludedNodes)
	encoded, err := json.Marshal(generated)
	if err != nil {
		return SelectorEditor{}, err
	}
	e.EditorState = t.editorState(doc, generated)
	marked, err := json.Marshal(e.MarkedPosts)
	if err != nil {
		return SelectorEditor{}, err
	}
	err = s.DB.QueryRowContext(ctx, `
		INSERT INTO selector_editors
			(user_id, feed_id, simplified_page, marked_posts, excluded_links, excluded_nodes, extraction_rules, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now() + interval '48 hours')
		RETURNING id, expires_at;
	`, uid, feedID, page, string(marked), e.ExcludedLinks, e.ExcludedNodes, string(encoded)).Scan(&e.ID, &e.ExpiresAt)
	if err != nil {
		return SelectorEditor{}, err
	}
	return e, nil
}

// loadSelectorEditor returns the page, the marks and the rules of the editor
// id of the user uid, and when the editor expires. It fails
// with ErrEditorNotFound when there is no such editor, and with
// ErrEditorExpired when it expired.
func (s *Service) loadSelectorEditor(
	ctx context.Context,
	uid user.UserID,
	id int,
) (string, Marks, ExtractionRules, time.Time, error) {
	var page, marked, stored string
	var marks Marks
	var rules ExtractionRules
	var expiresAt time.Time
	var expired bool
	types := pgtype.NewMap()
	err := s.DB.QueryRowContext(ctx, `
		SELECT
			simplified_page, marked_posts, excluded_links, excluded_nodes, extraction_rules,
			expires_at, expires_at <= now()
		FROM selector_editors
		WHERE id = $1 AND user_id = $2;
	`, id, uid).Scan(
		&page,
		&marked,
		types.SQLScanner(&marks.ExcludedLinks),
		types.SQLScanner(&marks.ExcludedNodes),
		&stored,
		&expiresAt,
		&expired,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return "", Marks{}, ExtractionRules{}, time.Time{}, ErrEditorNotFound
	} else if err != nil {
		return "", Marks{}, ExtractionRules{}, time.Time{}, err
	}
	if expired {
		return "", Marks{}, ExtractionRules{}, time.Time{}, ErrEditorExpired
	}
	if err := json.Unmarshal([]byte(marked), &marks.MarkedPosts); err != nil {
		return "", Marks{}, ExtractionRules{}, time.Time{}, err
	}
	if err := json.Unmarshal([]byte(stored), &rules); err != nil {
		return "", Marks{}, ExtractionRules{}, time.Time{}, err
	}
	return page, marks, rules, expiresAt, nil
}

// GetSelectorEditor returns the editor id of the user uid with its stored
// marks and what its stored rules find, such as after
// the app was killed while the editor was open. The page is not fetched again,
// since the marks refer to the nodes of the stored page. Getting it does not
// extend the expiry.
func (s *Service) GetSelectorEditor(ctx context.Context, uid user.UserID, id int) (SelectorEditor, error) {
	page, marks, rules, expiresAt, err := s.loadSelectorEditor(ctx, uid, id)
	if err != nil {
		return SelectorEditor{}, err
	}
	doc, t, err := parseEditorPage(page)
	if err != nil {
		return SelectorEditor{}, err
	}
	state := t.editorState(doc, rules)
	return SelectorEditor{ID: id, ExpiresAt: expiresAt, Page: page, Marks: marks, EditorState: state}, nil
}

// UpdateSelectorEditorMarks replaces the marks of the editor id of the user
// uid with marks, generates the rules again, and
// returns what they find. It fails with ErrInvalidMarks when marks are not
// valid on the page of the editor (see resolveMarks).
func (s *Service) UpdateSelectorEditorMarks(
	ctx context.Context,
	uid user.UserID,
	id int,
	marks Marks,
) (EditorState, error) {
	page, _, _, _, err := s.loadSelectorEditor(ctx, uid, id)
	if err != nil {
		return EditorState{}, err
	}
	// The page is parsed on each update rather than cached, since even a
	// large page parses in a few milliseconds.
	doc, t, err := parseEditorPage(page)
	if err != nil {
		return EditorState{}, err
	}
	posts, excluded, excludedNodes, err := t.resolveMarks(marks)
	if err != nil {
		return EditorState{}, err
	}
	rules := t.generateRules(posts, excluded, excludedNodes)
	generated, err := json.Marshal(rules)
	if err != nil {
		return EditorState{}, err
	}
	if marks.MarkedPosts == nil {
		marks.MarkedPosts = []MarkedPostIDs{}
	}
	if marks.ExcludedLinks == nil {
		marks.ExcludedLinks = []string{}
	}
	if marks.ExcludedNodes == nil {
		marks.ExcludedNodes = []int{}
	}
	marked, err := json.Marshal(marks.MarkedPosts)
	if err != nil {
		return EditorState{}, err
	}
	res, err := s.DB.ExecContext(ctx, `
		UPDATE selector_editors
		SET marked_posts = $3, excluded_links = $4, excluded_nodes = $5, extraction_rules = $6
		WHERE id = $1 AND user_id = $2;
	`, id, uid, string(marked), marks.ExcludedLinks, marks.ExcludedNodes, string(generated))
	if err != nil {
		return EditorState{}, err
	}
	// The editor was deleted after it was loaded.
	if n, err := res.RowsAffected(); err != nil {
		return EditorState{}, err
	} else if n == 0 {
		return EditorState{}, ErrEditorNotFound
	}
	return t.editorState(doc, rules), nil
}

// CommitSelectorEditor saves the rules of the editor id of the user uid to
// the feed of the editor, stores the posts that they find on the page of the editor
// as entries of the feed, and deletes the editor. A web page has no selectors
// when it is subscribed, so this is when its first entries appear. Entries
// that are already stored are left unchanged. The rules are shared by all
// subscribers, as the feed is, and the last commit wins. It fails with
// ErrNoSelectors when the rules of the editor have no selectors. An expired editor is kept,
// as it is until DeleteExpiredSelectorEditors deletes it.
func (s *Service) CommitSelectorEditor(ctx context.Context, uid user.UserID, id int) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var feedID int
	var page, rules string
	var expired bool
	err = tx.QueryRowContext(ctx, `
		SELECT feed_id, simplified_page, extraction_rules, expires_at <= now()
		FROM selector_editors
		WHERE id = $1 AND user_id = $2
		FOR UPDATE;
	`, id, uid).Scan(&feedID, &page, &rules, &expired)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrEditorNotFound
	} else if err != nil {
		return err
	}
	if expired {
		return ErrEditorExpired
	}
	var r ExtractionRules
	if err := json.Unmarshal([]byte(rules), &r); err != nil {
		return err
	}
	if len(r.Selectors) == 0 {
		return ErrNoSelectors
	}
	doc, _, err := parseEditorPage(page)
	if err != nil {
		return err
	}
	// The open checked that the feed is unstructured, and a feed never
	// changes its kind.
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE feeds SET extraction_rules = $1 WHERE id = $2;`,
		rules,
		feedID,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM selector_editors WHERE id = $1;`, id); err != nil {
		return err
	}
	// The entries are stored before the commit, so that a failure keeps the
	// editor for another try. Storing them again changes nothing.
	posts := ExtractPosts(doc, r)
	items := make([]*gofeed.Item, 0, len(posts))
	for _, p := range posts {
		items = append(items, itemOfPost(p))
	}
	if _, err := saveEntries(ctx, s.DB, feedID, items); err != nil {
		return err
	}
	return tx.Commit()
}

// itemOfPost returns the feed item of a post that selectors extracted from a
// web page. A post has no GUID, so its link identifies the entry. A pub date
// is always in RFC 3339 (see SimplifyPage).
func itemOfPost(post ExtractedPost) *gofeed.Item {
	item := &gofeed.Item{
		Link:        post[PostLink],
		Title:       post[PostTitle],
		Description: post[PostBody],
	}
	if date, err := time.Parse(time.RFC3339, post[PostPubDate]); err == nil {
		item.PublishedParsed = &date
	}
	return item
}

// CloseSelectorEditor deletes the editor id of the user uid without saving
// its rules. An expired editor is deleted too.
func (s *Service) CloseSelectorEditor(ctx context.Context, uid user.UserID, id int) error {
	res, err := s.DB.ExecContext(ctx, `
		DELETE FROM selector_editors WHERE id = $1 AND user_id = $2;
	`, id, uid)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrEditorNotFound
	}
	return nil
}

// DeleteExpiredSelectorEditors deletes every expired selector editor, such as
// one whose close request never reached the server, and returns how many it
// deleted.
func DeleteExpiredSelectorEditors(ctx context.Context, db *sql.DB) (int64, error) {
	res, err := db.ExecContext(ctx, `DELETE FROM selector_editors WHERE expires_at < now();`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
