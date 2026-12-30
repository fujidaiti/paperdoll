// Outputs, as output.code, the 6-digit verification code in the NTH email
// sent to ADDRESS (1 = the first one sent, the default), waiting until it
// arrives.
//
// It reads the emails from the mail server's HTTP API, whose URL the runner
// passes as MAIL_API. The runner empties the mailbox after each flow.
const api = `${MAIL_API}/api/v1`;
const nth = typeof NTH === "undefined" ? 1 : Number(NTH);
const query = encodeURIComponent(`to:"${ADDRESS}"`);

// Maestro's JavaScript has no sleep, so poll until the email arrives.
const deadline = Date.now() + 30000;
let messages;
while (true) {
  const res = http.get(`${api}/search?query=${query}`);
  if (!res.ok) {
    throw new Error(`failed to search emails (${res.status}): ${res.body}`);
  }
  // Newest first.
  messages = json(res.body).messages;
  if (messages.length >= nth) {
    break;
  }
  if (Date.now() > deadline) {
    throw new Error(
      `expected ${nth} emails to ${ADDRESS} within 30 s, got ${messages.length}`,
    );
  }
}

const res = http.get(`${api}/message/${messages[messages.length - nth].ID}`);
if (!res.ok) {
  throw new Error(`failed to read the email (${res.status}): ${res.body}`);
}
const email = json(res.body);
const body = email.HTML || email.Text;
// Exactly one 6-digit number must appear, so a change to the email template
// fails here instead of yielding a wrong code.
const codes = body.match(/\b\d{6}\b/g) || [];
if (codes.length !== 1) {
  throw new Error(
    `expected one 6-digit number in the email, found ${codes.length}: ${body}`,
  );
}
output.code = codes[0];
