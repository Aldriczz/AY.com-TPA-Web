// Stands in for the Flask classifier, which needs Python and scikit-learn. It accepts every message,
// except that one containing "[filter down]" gets the error Flask gives when its model is missing.
import { createServer } from "node:http";
import { text } from "node:stream/consumers";

createServer(async (req, res) => {
  const down = (await text(req)).includes("[filter down]");
  res.writeHead(down ? 500 : 200, { "Content-Type": "application/json" });
  res.end(JSON.stringify(down ? { error: "Model not loaded." } : { prediction: "ham" }));
}).listen(58000, "127.0.0.1");
