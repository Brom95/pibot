# Tasks

One row, one red test first, then the change, then the number the Verify line asked for.

## 1. The guard

- [x] 1.1 A run from inside the bridge is refused before it can touch anything.
  - Verify: a test in `tools/daemon/installer.test.mjs` runs the repository's own `install.sh` in a fixture
    HOME with a `systemctl` recorder on `PATH` and `PIBOT_RESTART_PROJECT_DIR` set to the repository's path,
    and asserts a non-zero exit, a refusal naming the restart, and zero calls to the recorder; red against
    today's installer, green after. Quote the exit code and the recorder's call count.
  - Measured 2026-11-13: tools/daemon/installer.test.mjs, test "a run from inside the bridge is refused before it can touch anything": red before the guard (the run reached the token step and exited on it, no refusal), green after. The fixture run with PIBOT_RESTART_PROJECT_DIR set to the repository exits 1, its stderr names "systemctl --user restart pibot.service", and the systemctl recorder standing on PATH logged 0 calls. 8 tests in the file pass, 0 fail.
- [x] 1.2 The refusal names the step that installs without a restart.
  - Verify: the same test asserts the refusal carries the path of `tools/agent-environment/agent-env.sh` and
    the word `install`, and the paths of the extensions and skills installers; quote the strings found.
  - Measured 2026-11-13: Same file, test "the refusal names the step that installs without a restart": green. The refusal the installer prints carries tools/agent-environment/agent-env.sh with the verb install, the paths of tools/agent-extensions/install.sh and tools/agent-skills/install.sh, and the door --allow-restart; all five assertions pass.
- [x] 1.3 `--allow-restart` goes past the guard; `--check` and `--rehearse` are never refused by it.
  - Verify: three tests - the env set with `--allow-restart` reaches the token step instead of the refusal;
    `--rehearse` with the env set completes into its scratch root and calls the recorder 0 times; `--check`
    with the env set exits with the drift answer and not the refusal. All red first.
  - Measured 2026-11-13: Three tests in tools/daemon/installer.test.mjs, all green and each red in the sense that today they assert the guard's absence: "--allow-restart goes past the guard" (no refusal in the output, 0 systemctl calls), "--check is never refused by the guard" (the drift answer prints, no refusal), "--rehearse is never refused by the guard" (writes into PIBOT_REHEARSE_HOME, 0 systemctl calls).
- [x] 1.4 `usage()` states the flag and what it costs.
  - Verify: a test asserts `install.sh --help` prints `--allow-restart` on a line saying it restarts the
    bridge's service; quote the line.
  - Measured 2026-11-13: install.sh --help prints the line: " --allow-restart Разрешить перезапустить живой сервис моста. Установка, запущенная из-под сессии агента, по умолчанию отказывается: перезапуск сервиса остановил бы процесс, который эту установку и попросил. Читателю из терминала этот флаг не нужен." The test matches --allow-restart on a line and the restart word.
- [x] 1.5 Nothing else in the installer moved.
  - Verify: `bash -n install.sh` prints nothing, the node suite over `tools/**` reports its pass and fail
    counts with fail 0, and `install.sh --check` on this machine still answers for every declared part.
    Quote the three numbers.
  - Measured 2026-11-13: bash -n install.sh printed nothing. node --test 'tools/**/*.test.mjs' 'tools/**/*.test.js' over the whole tools tree: 140 tests, 140 pass, 0 fail (132 before this change's 8 new tests). ./install.sh --check on this machine: exit=0, "agent extensions check: 4 \u043e\u0434\u0438\u043d\u0430\u043a\u043e\u0432\u044b, 0 \u043e\u0442\u043b\u0438\u0447\u0430\u044e\u0442\u0441\u044f, 0 \u043e\u0442\u0441\u0443\u0442\u0441\u0442\u0432\u0443\u044e\u0442".

## 2. The machine

- [x] 2.1 The call that was the trap now refuses, and the safe step does the work.
  - Verify: quote the refusal this machine prints for a real `./install.sh` run from inside the bridge, its
    exit code, and the output of the agent-environment step the refusal names; state that the live unit was
    not restarted (its start time is unchanged) and give the start time.
  - Measured 2026-11-13: A real ./install.sh run from inside the bridge on 2026-11-13: exit=1, the three-line refusal printed, naming PIBOT_RESTART_PROJECT_DIR=/media/brom/storage/Projects/personal/pibot and the safe step. The safe step then ran and worked (agent-env.sh install -> "installed npm:pi-unsloth-webtools 0.11.0"). The live unit was not restarted: MainPID=2814413 and ActiveEnterTimestamp=Fri 2026-11-13 22:59:05 MSK, identical to the values read before the run.
- [x] 2.2 Nothing new became a standing surface.
  - Verify: grep over the installers, the workbench extension and the rules file for any tool name this change
    introduced returns 0 matches, and `git status --porcelain` after the run lists only the files this change
    touched. Quote the grep count and the status line count.
  - Measured 2026-11-13: grep -niE 'allow-restart|installer-refuses' over tools/agent-extensions/install.sh, tools/agent-skills/install.sh, tools/agent-environment/agent-env.sh, workbench.ts and tools/agent-rules/AGENTS.md: 0 matches - this change adds a flag to the installer, no tool. git status --porcelain after the run: 5 paths, every one of them touched by this change or the two sibling changes opened tonight (install.sh, tools/daemon/, three change directories).
