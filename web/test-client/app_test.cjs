const { test } = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const { browser } = require("./app_test_helpers.cjs");

const persisted = {
  type: "new_message",
  payload: {
    event_id: "11111111-1111-4111-8111-111111111111", message_id: 42,
    sender_name: "alice", content: "hello", sent_at: "2026-10-10T12:00:00Z",
  },
};

test("repeated live events render once by database message ID", () => {
  const app = browser();
  const replay = `routeEvent(${JSON.stringify(persisted)})`;
  vm.runInContext(replay, app.context);
  vm.runInContext(replay, app.context);
  assert.equal(app.messages.length, 1);
  assert.match(app.messages[0], /alice: hello/);
  vm.runInContext(`routeEvent(${JSON.stringify({ ...persisted, payload: { ...persisted.payload, message_id: 43 } })})`, app.context);
  assert.equal(app.messages.length, 2);
});

test("room labels change only on server confirmation", () => {
  const app = browser();
  vm.runInContext('routeEvent({type:"room_changed",payload:{name:"general",channel_id:"resolved"}})', app.context);
  assert.equal(app.nodes.get("room-label").textContent, "general");
  vm.runInContext('routeEvent({type:"error",payload:{message:"could not join channel"}})', app.context);
  assert.equal(app.nodes.get("room-label").textContent, "general");
});

test("logout resets rendered-message deduplication", async () => {
  const app = browser();
  const replay = `routeEvent(${JSON.stringify(persisted)})`;
  vm.runInContext(replay, app.context);
  await vm.runInContext("revokeAndLogout()", app.context);
  vm.runInContext(replay, app.context);
  assert.equal(app.messages.length, 1);
});
