// Stands in for an OpenAI-compatible API. PUT /answer sets what the model
// "reads" from the next receipts; without it no value is found.
import { createServer } from "node:http";

const nothing = {
  date: null,
  supplier: null,
  currency: null,
  gross: null,
  cost_type: null,
  vat: [],
  recipient: null,
  uncertain: [],
};
let answer = nothing;

const body = async (req) => {
  let text = "";
  for await (const chunk of req) text += chunk;
  return text;
};

createServer(async (req, res) => {
  const text = await body(req);
  res.setHeader("Content-Type", "application/json");
  if (req.method === "PUT") {
    answer = { ...nothing, ...JSON.parse(text) };
    res.end("{}");
  } else if (answer.fail) {
    res.statusCode = 400;
    res.end("{}");
  } else {
    res.end(JSON.stringify({ choices: [{ message: { content: JSON.stringify(answer) } }] }));
  }
}).listen(Number(process.argv[2]), "127.0.0.1");
