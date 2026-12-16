// Outputs, as output.code, the 6-digit verification code in the newest email
// sent to ADDRESS, after waiting until COUNT emails (default 1) have arrived.
//
// It reads the emails from the mail server's HTTP API, which the runner binds
// to localhost:8026, and empties after each flow.
const api = 'http://localhost:8026/api/v1';
const expected = typeof COUNT === 'undefined' ? 1 : Number(COUNT);
const query = encodeURIComponent(`to:"${ADDRESS}"`);

// Maestro's JavaScript has no sleep, so poll until the email arrives. Each
// request is local and takes a few milliseconds.
const deadline = Date.now() + 30000;
let messages;
while (true) {
  const res = http.get(`${api}/search?query=${query}`);
  if (!res.ok) {
    throw new Error(`failed to search emails (${res.status}): ${res.body}`);
  }
  // Newest first.
  messages = json(res.body).messages;
  if (messages.length >= expected) {
    break;
  }
  if (Date.now() > deadline) {
    throw new Error(
      `expected ${expected} emails to ${ADDRESS} within 30 s, got ${messages.length}`,
    );
  }
}

const res = http.get(`${api}/message/${messages[0].ID}`);
if (!res.ok) {
  throw new Error(`failed to read the email (${res.status}): ${res.body}`);
}
const email = json(res.body);
const body = email.HTML || email.Text;
// Exactly one 6-digit number must appear, so a change to the email template
// fails here instead of yielding a wrong code.
const codes = body.match(/\b\d{6}\b/g) || [];
if (codes.length !== 1) {
  throw new Error(`expected one 6-digit number in the email, found ${codes.length}: ${body}`);
}
output.code = codes[0];
