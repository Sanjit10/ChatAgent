const fs = require("node:fs");
const vm = require("node:vm");

function browser() {
  const nodes = new Map();
  const messages = [];
  function node() {
    return {
      value: "", textContent: "", elements: [],
      classList: { add() {}, remove() {}, toggle() {} },
      addEventListener() {}, setAttribute() {}, focus() {},
      appendChild(row) { messages.push(row.textContent); },
      replaceChildren() { messages.length = 0; },
    };
  }
  const context = vm.createContext({
    TextEncoder,
    document: {
      getElementById(id) {
        if (!nodes.has(id)) nodes.set(id, node());
        return nodes.get(id);
      },
      createElement: node,
    },
    window: { setInterval() {}, addEventListener() {} },
  });
  vm.runInContext(fs.readFileSync(`${__dirname}/app.js`, "utf8"), context);
  return { context, messages, nodes };
}

module.exports = { browser };
