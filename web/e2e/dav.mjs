// A WebDAV server with the folder /Belege in memory. PUT adds a file that
// looks an hour old, so the import does not wait for it to settle.
import { createServer } from "node:http";

const files = new Map();
const anHourAgo = () => new Date(Date.now() - 3_600_000).toUTCString();

const listing = () =>
  [...files]
    .filter(([path]) => path.split("/").length === 3)
    .map(
      ([path, file]) =>
        `<d:response><d:href>${path}</d:href><d:propstat><d:prop><d:resourcetype/>` +
        `<d:getcontentlength>${file.data.length}</d:getcontentlength><d:getlastmodified>${file.modified}</d:getlastmodified>` +
        `</d:prop><d:status>HTTP/1.1 200 OK</d:status></d:propstat></d:response>`,
    )
    .join("");

createServer(async (req, res) => {
  const chunks = [];
  for await (const chunk of req) chunks.push(chunk);
  const file = files.get(req.url);
  if (req.method === "PROPFIND") {
    res.statusCode = 207;
    res.end(`<?xml version="1.0"?><d:multistatus xmlns:d="DAV:">${listing()}</d:multistatus>`);
  } else if (req.method === "PUT") {
    files.set(req.url, { data: Buffer.concat(chunks), modified: anHourAgo() });
    res.writeHead(201).end();
  } else if (req.method === "MKCOL") {
    res.writeHead(201).end();
  } else if (req.method === "MOVE" && file) {
    files.delete(req.url);
    files.set(new URL(req.headers.destination).pathname, file);
    res.writeHead(201).end();
  } else if (req.method === "GET" && file) {
    res.end(file.data);
  } else {
    res.writeHead(req.url === "/" ? 200 : 404).end();
  }
}).listen(Number(process.argv[2]), "127.0.0.1");
