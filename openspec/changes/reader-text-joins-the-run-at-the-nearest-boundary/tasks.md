## 1. Reader texts and the boundaries they wait for

- [ ] 1.1 the bridge asks a ready pi to take every reader text queued at one boundary at that same boundary
  Verify: a test in internal/agent/pi drives the readiness sequence against a fake pi and fails today with no set_steering_mode frame sent; it passes when the sequence sends mode all, and a pi that refuses the frame still finishes raising
- [ ] 1.2 the run's record carries the wait between the hand-over of the reader's text and the boundary where the agent read it
  Verify: a test in internal/manager drives a fake agent that answers the steer with disposition queued and opens its next turn seconds later; it fails today because the record holds only the arrival name, and passes when the record also names the boundary and the seconds between the two
- [ ] 1.3 the boundary wait is read from the journal again once the mode frame runs, and the reading script is kept where the next review can re-run it
  Verify: not a test: the same journal reading is re-run and its evidence quotes count, median, p90 and max for the window before the mode frame and after it, naming the unit and the window; the script lives in tools/measure so the next review takes it again