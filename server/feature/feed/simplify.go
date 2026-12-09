package feed

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

// SimplifyPage converts the HTML page raw into a simplified HTML document,
// on which post selectors run (see PostSelector), and which the client shows
// to the user to build them. fallbackURL is the URL of the page when it has no
// canonical link.
//
// The document has the title and the URL of the page in its head:
//
//	<title>The title</title>
//	<link rel="canonical" href="https://example.com/">
//
// Its body keeps the main content of the page, simplified into containers and
// values (see isValue):
//
//   - A container is an element with child elements. It keeps the tag and the
//     classes of the element that it comes from, and an "href" when it is a
//     link.
//   - A value is a plain text, or an element with a text and without child
//     elements. Text formatting and line breaks are dropped, so that a value
//     is a text on one line. Nested elements that hold only a text are merged
//     into the outermost one, with the classes of all of them.
//   - A value keeps a link as "href" on its element, whatever the tag, when
//     the link covers its whole text. A link that covers only part of a text
//     splits it into values: the text before the link, the link, and the text
//     after it.
//   - An image is an "img" with "src" and "alt", which may be missing.
//   - A time is a "time" element with its timestamp in RFC 3339 and UTC as its
//     text, at 00:00:00 when the page gives only a date. A text that is only a
//     date becomes a time too.
//   - Classes are cleaned by cleanClasses, and links are absolute http or
//     https URLs.
//
// There is no whitespace between the nodes, since every text is a value.
//
// Each element of the body has its node ID in a "data-id" attribute. The node
// ID of a node is its position among the page nodes of the page in document
// order (see pageIndex), so the body is 0. A text node cannot carry an
// attribute, so a reader of the page computes the IDs of the plain texts as it
// walks the page nodes.
func SimplifyPage(raw []byte, fallbackURL string) (string, error) {
	root, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	var head, body *html.Node
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if n.Data == "head" && head == nil {
			head = n
		}
		if n.Data == "body" && body == nil {
			body = n
		}
	}
	if body == nil {
		return "", fmt.Errorf("no body")
	}

	canonical := ""
	title := ""
	if head != nil {
		for n := range head.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			switch {
			case n.Data == "title" && title == "" && n.FirstChild != nil:
				title = normalizeSpace(n.FirstChild.Data)
			case n.Data == "link" && attr(n, "rel") == "canonical" && attr(n, "href") != "":
				canonical = attr(n, "href")
			}
		}
	}
	base, err := url.Parse(fallbackURL)
	if err != nil {
		return "", err
	}
	// A relative canonical link would make every link relative.
	if canonical != "" {
		if base, err = base.Parse(canonical); err != nil {
			return "", err
		}
	}
	// The main content of a page holds its posts, and the rest is site
	// navigation, sidebars and footers. A page can have several mains, of
	// which only one is shown, so all of them are kept.
	var mains []*html.Node
	var findMains func(n *html.Node)
	findMains = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || isDropped(c) {
				continue
			}
			if c.Data == "main" || strings.EqualFold(attr(c, "role"), "main") {
				mains = append(mains, c)
			} else {
				findMains(c)
			}
		}
	}
	findMains(body)
	if len(mains) > 0 {
		body = &html.Node{Type: html.ElementNode, Data: "body", DataAtom: body.DataAtom, Attr: body.Attr}
		for _, m := range mains {
			m.Parent.RemoveChild(m)
			body.AppendChild(m)
		}
	}

	s := &simplifier{base: base}
	simple := s.convert(body)
	if simple == nil || isValue(simple) {
		wrapper := newElement("body", nil)
		if simple != nil {
			wrapper.AppendChild(simple)
		}
		simple = wrapper
	}
	titleElem := newElement("title", nil)
	titleElem.AppendChild(newText(title))
	headElem := newElement("head", nil)
	headElem.AppendChild(titleElem)
	headElem.AppendChild(newElement("link", nil, "rel", "canonical", "href", base.String()))
	htmlElem := newElement("html", nil)
	htmlElem.AppendChild(headElem)
	htmlElem.AppendChild(simple)
	doc := &html.Node{Type: html.DocumentNode}
	doc.AppendChild(&html.Node{Type: html.DoctypeNode, Data: "html"})
	doc.AppendChild(htmlElem)
	var rendered strings.Builder
	if err := html.Render(&rendered, doc); err != nil {
		return "", err
	}
	// The IDs are the positions in the tree that a reader of the page parses,
	// which can differ from the tree above: the parser moves or splits some
	// nodes, such as a block element inside a paragraph.
	parsed, err := html.Parse(strings.NewReader(rendered.String()))
	if err != nil {
		return "", err
	}
	for i, n := range newPageIndex(pageBody(parsed)).nodes {
		if n.Type == html.ElementNode {
			n.Attr = append(n.Attr, html.Attribute{Key: "data-id", Val: strconv.Itoa(i)})
		}
	}
	var b strings.Builder
	if err := html.Render(&b, parsed); err != nil {
		return "", err
	}
	return b.String(), nil
}

type simplifier struct {
	base *url.URL
}

// newElement returns the element tag with the classes cls and the attributes
// in attrs, given as pairs of a key and a value. Empty classes and values are
// left out.
func newElement(tag string, cls []string, attrs ...string) *html.Node {
	n := &html.Node{Type: html.ElementNode, Data: tag}
	if len(cls) > 0 {
		n.Attr = append(n.Attr, html.Attribute{Key: "class", Val: strings.Join(cls, " ")})
	}
	for i := 0; i < len(attrs); i += 2 {
		if attrs[i+1] != "" {
			n.Attr = append(n.Attr, html.Attribute{Key: attrs[i], Val: attrs[i+1]})
		}
	}
	return n
}

func newText(text string) *html.Node {
	return &html.Node{Type: html.TextNode, Data: text}
}

// newValue returns the value element tag with the text and the attributes in
// attrs (see newElement).
func newValue(tag string, cls []string, text string, attrs ...string) *html.Node {
	n := newElement(tag, cls, attrs...)
	n.AppendChild(newText(text))
	return n
}

// Elements that never carry post content.
var droppedTags = map[string]bool{
	"script": true, "style": true, "noscript": true, "template": true,
	"svg": true, "canvas": true, "video": true, "audio": true,
	"form": true, "input": true, "button": true, "select": true,
	"textarea": true, "label": true, "dialog": true, "link": true,
	"meta": true, "source": true, "object": true, "embed": true, "map": true,
	"iframe": true,
}

// Elements that only format text, so that their content is part of the
// surrounding text. Links are included, but a link splits the text around it
// (see hasInnerLink).
var inlineTags = map[string]bool{
	"a":    true,
	"span": true, "b": true, "i": true, "em": true, "strong": true,
	"small": true, "code": true, "mark": true, "sup": true, "sub": true,
	"u": true, "s": true, "abbr": true, "cite": true, "q": true, "kbd": true,
	"br": true, "wbr": true, "font": true, "bdi": true, "bdo": true,
}

var headingTags = map[string]bool{
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
}

var displayNone = regexp.MustCompile(`display\s*:\s*none`)

// Classes that hide an element visually and leave it only to screen readers.
var screenReaderClasses = map[string]bool{
	"screen-reader-text": true, "screen-reader-only": true, "sr-only": true,
	"m-sr-only": true, "visually-hidden": true, "visuallyhidden": true,
}

// cssSize matches a CSS width or height in pixels.
var cssSize = regexp.MustCompile(`(?:^|[;\s])(width|height)\s*:\s*(\d+)px`)

// isSmall reports whether the image n shows no content because of its size:
// it is one pixel wide or high, such as a tracking pixel or a spacer, or it is
// at most 92 pixels on both sides, such as an icon, a bullet or an avatar. The
// size comes from the attributes or the inline style. A size of zero counts as
// unknown, since some pages size their images by CSS after setting zero in the
// attributes.
func isSmall(n *html.Node) bool {
	size := map[string]int{}
	for _, key := range []string{"width", "height"} {
		if v, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(attr(n, key)), "px")); err == nil {
			size[key] = v
		}
	}
	for _, m := range cssSize.FindAllStringSubmatch(attr(n, "style"), -1) {
		size[m[1]], _ = strconv.Atoi(m[2])
	}
	w, h := size["width"], size["height"]
	return w == 1 || h == 1 || w > 0 && w <= 92 && h > 0 && h <= 92
}

// isDropped reports whether the element n and its content are never shown.
// A "hidden" class counts only without a responsive class such as
// "xl:block", which shows the element on some screens.
func isDropped(n *html.Node) bool {
	if droppedTags[n.Data] || hasAttr(n, "hidden") || displayNone.MatchString(attr(n, "style")) {
		return true
	}
	classes := strings.Fields(attr(n, "class"))
	for _, c := range classes {
		if screenReaderClasses[strings.ToLower(c)] {
			return true
		}
	}
	return slices.Contains(classes, "hidden") && !slices.ContainsFunc(classes, func(c string) bool {
		return strings.Contains(c, ":")
	})
}

// convert returns the node for the element n, or nil when n has no visible
// content.
func (s *simplifier) convert(n *html.Node) (node *html.Node) {
	if n.Type != html.ElementNode || isDropped(n) {
		return nil
	}
	switch n.Data {
	case "img":
		src := s.imageSource(n)
		if src == "" || isSmall(n) {
			return nil
		}
		return newElement("img", cleanClasses(n), "src", src, "alt", normalizeSpace(attr(n, "alt")))
	case "time":
		// The datetime attribute is preferred over the displayed text, but some
		// pages put a displayed text in it, such as "SEP 23, 2026". A time
		// element without a full date, such as "September 2026", is handled as
		// any other element, but as a span without classes, so that a node with
		// the tag "time" always has a timestamp.
		if val, ok := parseDate(attr(n, "datetime")); ok {
			return newValue("time", cleanClasses(n), val)
		}
		if val, ok := parseDate(textContent(n)); ok {
			return newValue("time", cleanClasses(n), val)
		}
		defer func() {
			if node != nil && tagOf(node) == "time" {
				node.Data = "span"
				node.Attr = slices.DeleteFunc(node.Attr, func(a html.Attribute) bool { return a.Key == "class" })
			}
		}()
	}
	// Separate items laid out side by side, such as "<span>Video</span>
	// <span>Title</span> <span>0:48</span>", are split into values, so that
	// each can be a field of a post. A heading or a link stays one value,
	// since it is one title.
	split := !headingTags[n.Data] && n.Data != "a"
	separate := split && countApart(slices.Collect(n.ChildNodes())) >= 2
	if isTextOnly(n) && !hasDateText(n) && !s.hasInnerLink(n) && !separate {
		return s.textValue(n)
	}

	// Mixed content: element children are converted recursively, and runs of
	// text and inline elements between them become values.
	var children []*html.Node
	var run []*html.Node
	flush := func() {
		if split && countApart(run) >= 2 {
			var part []*html.Node
			flushPart := func() {
				if t := normalizeSpace(joinText(part)); t != "" {
					children = append(children, newText(t))
				}
				part = nil
			}
			for _, c := range run {
				if c.Type == html.ElementNode && !formattingTags[c.Data] {
					flushPart()
					if v := s.textValue(c); v != nil {
						children = append(children, v)
					}
				} else {
					part = append(part, c)
				}
			}
			flushPart()
			run = nil
			return
		}
		var elems []*html.Node
		for _, c := range run {
			if c.Type == html.ElementNode {
				elems = append(elems, c)
			}
		}
		var text strings.Builder
		for _, c := range run {
			if c.Type == html.TextNode {
				text.WriteString(c.Data)
			}
		}
		// A run of a single element, such as a span, is a value of its own.
		if len(elems) == 1 && strings.TrimSpace(text.String()) == "" {
			if v := s.textValue(elems[0]); v != nil {
				children = append(children, v)
			}
		} else {
			if t := normalizeSpace(joinText(run)); t != "" {
				children = append(children, newText(t))
			}
		}
		run = nil
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type == html.TextNode && isDate(c.Data):
			flush()
			val, _ := parseDate(c.Data)
			children = append(children, newValue("time", nil, val))
		case c.Type == html.TextNode:
			run = append(run, c)
		case c.Type == html.ElementNode && (c.Data == "br" || c.Data == "wbr"):
			// A line break only separates words, so that an element followed
			// by a break is still a value of its own.
			if c.Data == "br" {
				run = append(run, &html.Node{Type: html.TextNode, Data: " "})
			}
		case c.Type == html.ElementNode && inlineTags[c.Data] && isTextOnly(c) && !hasDateText(c) && !s.hasLink(c):
			run = append(run, c)
		case c.Type == html.ElementNode:
			if child := s.convert(c); child != nil {
				flush()
				children = append(children, child)
			}
		}
	}
	flush()
	if len(children) == 0 {
		return nil
	}

	link := ""
	if n.Data == "a" {
		link = s.resolve(attr(n, "href"))
	}
	// Wrappers stay containers even around a single node, so that a post keeps
	// its depth when it lacks some of its values. A heading is not a wrapper:
	// it gives its tag and its classes to the text inside it.
	if v := children[0]; headingTags[n.Data] && len(children) == 1 && isValue(v) &&
		tagOf(v) != "img" && tagOf(v) != "time" {
		return newValue(n.Data, appendClasses(cleanClasses(n), classesOf(v)), textOf(v), "href", linkOf(v))
	}
	container := newElement(n.Data, cleanClasses(n), "href", link)
	for _, c := range children {
		container.AppendChild(c)
	}
	return container
}

// textValue returns the value for the text-only element n, or nil when it
// has no text. Elements that are the only content of their parent are merged
// into one value, which takes a link from any of them, so that
// "<span><a>Title</a></span>" becomes one value with a link.
func (s *simplifier) textValue(n *html.Node) *html.Node {
	text := normalizeSpace(textContent(n))
	if text == "" {
		return nil
	}
	var cls []string
	link := ""
	for e := n; e != nil; e = onlyChild(e) {
		cls = appendClasses(cls, cleanClasses(e))
		if e.Data == "a" && link == "" {
			link = s.resolve(attr(e, "href"))
		}
	}
	return newValue(n.Data, cls, text, "href", link)
}

// Date formats of texts, with the month name in any letter case.
var dateLayouts = []string{
	"January 2, 2006", "Jan 2, 2006", "2 January 2006", "2 Jan 2006",
	"1/2/2006", "2006/1/2", "2006-01-02", "2006年1月2日", time.RFC3339,
}

// parseDate returns the timestamp of the text s in RFC 3339 and UTC, with
// the time 00:00:00 when s has none. It fails unless s is only a date with a
// year, a month and a day, such as "Sep 25, 2026", and not a text that
// contains a date.
func parseDate(s string) (string, bool) {
	s = normalizeSpace(s)
	for _, layout := range dateLayouts {
		t, err := time.Parse(layout, s)
		if err != nil {
			continue
		}
		return t.UTC().Format(time.RFC3339), true
	}
	return "", false
}

func isDate(s string) bool {
	_, ok := parseDate(s)
	return ok
}

// hasDateText reports whether a text under n, apart from those under dropped
// elements, is a date. Such texts become values of their own.
func hasDateText(n *html.Node) bool {
	for c := range n.ChildNodes() {
		switch {
		case c.Type == html.TextNode && isDate(c.Data):
			return true
		case c.Type == html.ElementNode && !isDropped(c) && hasDateText(c):
			return true
		}
	}
	return false
}

// hasInnerLink reports whether a link under n covers only part of its text,
// such as a link in a sentence, or a title link followed by ", date". The
// link then becomes a value of its own, so that it can be a field of a post.
func (s *simplifier) hasInnerLink(n *html.Node) bool {
	e := n
	for {
		if e.Data == "a" && s.resolve(attr(e, "href")) != "" {
			return false
		}
		next := onlyChild(e)
		if next == nil {
			return s.hasLink(e)
		}
		e = next
	}
}

// hasLink reports whether n or an element under it, apart from dropped
// elements, is a link.
func (s *simplifier) hasLink(n *html.Node) bool {
	if n.Data == "a" && s.resolve(attr(n, "href")) != "" {
		return true
	}
	for c := range n.ChildNodes() {
		if c.Type == html.ElementNode && !isDropped(c) && s.hasLink(c) {
			return true
		}
	}
	return false
}

// onlyChild returns the only child element of n, or nil when n has other
// content.
func onlyChild(n *html.Node) *html.Node {
	var only *html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type == html.TextNode && strings.TrimSpace(c.Data) != "":
			return nil
		case c.Type == html.ElementNode && !isDropped(c) && c.Data != "br" && c.Data != "wbr":
			if only != nil {
				return nil
			}
			only = c
		}
	}
	return only
}

// countApart returns the number of elements in nodes that are laid out apart
// from the text next to them, which are those other than formatting, and
// that have text.
func countApart(nodes []*html.Node) int {
	count := 0
	for _, n := range nodes {
		if n.Type == html.ElementNode && !isDropped(n) && !formattingTags[n.Data] && n.Data != "br" &&
			strings.TrimSpace(textContent(n)) != "" {
			count++
		}
	}
	return count
}

// isTextOnly reports whether n contains nothing but text and inline
// elements.
func isTextOnly(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || isDropped(c) {
			continue
		}
		if !inlineTags[c.Data] || !isTextOnly(c) {
			return false
		}
	}
	return true
}

// imageSource picks a usable absolute URL for an img, preferring real URLs
// over inline data placeholders used by lazy loading.
func (s *simplifier) imageSource(n *html.Node) string {
	candidates := []string{
		attr(n, "src"),
		attr(n, "data-src"),
		firstSrcset(attr(n, "srcset")),
		firstSrcset(attr(n, "data-srcset")),
	}
	for _, c := range candidates {
		if c == "" || strings.HasPrefix(c, "data:") {
			continue
		}
		return s.resolve(c)
	}
	return ""
}

func firstSrcset(v string) string {
	first, _, _ := strings.Cut(v, ",")
	fields := strings.Fields(first)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

// resolve returns the absolute URL of ref, or "" unless it is a web page or
// file, since a post links to one, unlike links such as mailto: or feed:.
func (s *simplifier) resolve(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := s.base.Parse(ref)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

// textContent concatenates the text under n, skipping dropped elements.
func textContent(n *html.Node) string {
	return joinText(slices.Collect(n.ChildNodes()))
}

// Elements that format part of a text, which can be part of a word, such as
// "un<b>believ</b>able". Other elements, such as spans, are often laid out
// apart from the text next to them, with no space between them in the HTML.
var formattingTags = map[string]bool{
	"b": true, "i": true, "em": true, "strong": true,
	"small": true, "code": true, "mark": true, "sup": true, "sub": true,
	"u": true, "s": true, "abbr": true, "cite": true, "q": true, "kbd": true,
	"font": true, "bdi": true, "bdo": true, "wbr": true,
}

// Spaces added around an element are written as gaps first, and dropped
// before closing punctuation and after opening brackets, as in
// "<span>Tools</span>, <span>Kiro</span>".
const gap = "\x00"

var (
	gapBeforePunct  = regexp.MustCompile(gap + `+([,.;:!?)\]’'])`)
	gapAfterBracket = regexp.MustCompile(`([(\[])` + gap + `+`)
)

// joinText concatenates the text of nodes and their descendants, skipping
// dropped elements. The text of each element other than formatting is set
// apart by spaces, and line breaks become spaces.
func joinText(nodes []*html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
		case n.Type == html.ElementNode && n.Data == "br":
			b.WriteString(" ")
		case n.Type == html.ElementNode && !isDropped(n):
			apart := !formattingTags[n.Data]
			if apart {
				b.WriteString(gap)
			}
			for c := range n.ChildNodes() {
				walk(c)
			}
			if apart {
				b.WriteString(gap)
			}
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return closeGaps(b.String())
}

// closeGaps replaces the gaps in text with spaces, except before closing
// punctuation and after opening brackets.
func closeGaps(text string) string {
	text = gapBeforePunct.ReplaceAllString(text, "$1")
	text = gapAfterBracket.ReplaceAllString(text, "$1")
	return strings.ReplaceAll(text, gap, " ")
}

func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

var (
	plainClass      = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	classSeparators = regexp.MustCompile(`[-_]+`)
	// Mixes of letter cases that words do not have, such as "KxYrHG".
	hashCase = regexp.MustCompile(`[a-z][A-Z].*[A-Z]|[A-Z]{2}[a-z]|[a-z]{2}[A-Z]{2}`)
)

// cleanClasses returns the classes of n without the parts that change while
// the role of n stays the same, so that a selector does not depend on them:
//
//   - Classes with characters other than letters, digits, "-" and "_" are
//     dropped. These are utility classes with a variant or an arbitrary
//     value, such as "max-[1199px]:flex", which change with the design.
//   - Hash-like segments that build tools generate are removed from the
//     other classes with the separator before them, such as "KxYrHG" in
//     "List-module-scss-module__KxYrHG__item" or "24499" in "post-24499". A
//     class with nothing left is dropped.
func cleanClasses(n *html.Node) []string {
	var classes []string
	for c := range strings.FieldsSeq(attr(n, "class")) {
		if !plainClass.MatchString(c) {
			continue
		}
		segments := classSeparators.Split(c, -1)
		separators := classSeparators.FindAllString(c, -1)
		var b strings.Builder
		for i, seg := range segments {
			if isHashLike(seg) {
				continue
			}
			if b.Len() > 0 {
				b.WriteString(separators[i-1])
			}
			b.WriteString(seg)
		}
		if b.Len() > 0 {
			classes = appendClasses(classes, []string{b.String()})
		}
	}
	return classes
}

// isHashLike reports whether a segment of a class looks generated: at least
// 5 characters with a digit, or at most 8 letters in a mix of cases.
func isHashLike(seg string) bool {
	if len(seg) < 5 {
		return false
	}
	digits := strings.IndexFunc(seg, unicode.IsDigit) >= 0
	return digits || len(seg) <= 8 && hashCase.MatchString(seg)
}

// appendClasses appends the classes in b that a does not have to a.
func appendClasses(a, b []string) []string {
	for _, c := range b {
		if !slices.Contains(a, c) {
			a = append(a, c)
		}
	}
	return a
}
