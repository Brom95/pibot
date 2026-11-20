# Tasks

## 1. The successor opens its own record


- [ ] 1.1 An armed order raises a fresh host and asks it for a session of its own
  Verify: Go test in internal/manager (the hand-off case, the shape of manager_session_handoff_test.go): a chat whose run armed an order ends its host, and the fresh host is asked to open a session of its own naming the ordering record as its parent BEFORE the ordered prompt is delivered. Red first it fails reading the identity today's journal prints - the successor working in the same record that ordered it - and no new-session command stands in the recorded commands of the fake host.
- [ ] 1.2 The conversation is bound to the new record, and the report names it
  Verify: Test names two different paths - the record the successor works in and the record that ordered it - with the report kind of a successor in a record of its own; the wording test refuses the continued sentence for that case. Red first: the case answers the ordering record for both, which is today's fact.
- [ ] 1.3 A harness that cannot open a record says plainly that it continued
  Verify: Test with a host that refuses or does not answer the new-session command: the ordered prompt still arrives, the report is the continuation kind, the journal says the successor works in the record that ordered it, and no second order is spent for the same entry. Red first: the ask is attempted nowhere, so the fallback has no measured shape.