#!/usr/bin/env python3
"""Сколько обычных вызовов заменяет один глагол индекса - и где нас до сих пор нет.

Считает не «сколько раз глагол звали», а подстановку: на последовательностях
вызовов из файлов сессий всех проектов видно, цепочку из скольких bash/read вызовов
закрыл бы один вызов индекса. Правило классификации названо в CODE рядом с每条
 intent; совпало намерение - считается observed (сколько вызовов агент сделал) и
 after (сколько осталось бы с глаголом). Экономия = observed - after, и она считается
 по цепочкам, а не по одиночным вызовам: заменить один read одним body - ноль экономии.

Отдельной таблицей печатается то, что ripwire умеет и описывает в --help, а у нас
глагола нет: там, где нас нет, и где по правилам проекта нас ждут.

  python3 tools/measure/what-a-call-replaces.py            # все сессии
  python3 tools/measure/what-a-call-replaces.py 2026-11    # только файлы с такой датой в имени
"""
import collections
import glob
import importlib.util
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
_spec = importlib.util.spec_from_file_location("atu", os.path.join(HERE, "agent-tool-usage.py"))
atu = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(atu)

SESSIONS = os.path.expanduser("~/.pi/agent/sessions/*/*.jsonl")

# Намерение: (код, чем пахнет в bash/read, глагол индекса, сколько вызовов остаётся)
# CODE назван так, чтобы правило читалось прямо в таблице, а не в комментариях по ходу.
RULES = [
    ("grep_имя", re.compile(r"\b(rg|grep)\b.*(-[a-zA-Z]*[rRwa][a-zA-Z]*\s|-r)", 0),
     "callers/uses", 1, "один поиск по имени на символ: индекс отвечает одним вызовом"),
    ("grep_тело", re.compile(r"(sed -n '\d|awk 'NR|cat -n)", 0), "body", 1,
     "вырван кусок файла по номерам строк"),
    ("read_область", None, "body", 1, "read с offset/limit - то же чтение куска"),
    ("grep_тесты", re.compile(r"-[a-zA-Z]*l[a-zA-Z]*\b.*(_test\.go|\*_test|\*test|test_)", 0),
     "tests", 1, "поиск тестов по имени символа: индекс отвечает по графу, grep - по имени"),
    ("grep_буква", None, None, 0, "поиск буквальной строки - замене не подлежит, это grep"),
    ("ls_find", re.compile(r"\b(ls|find|tree|du)\b", 0), "file_map", 1, "карта файлов/дерева"),
    ("docs", re.compile(r"(openspec|NOTES\.md|README|\*\.md|SKILL\.md)", 0), "docs_recall", 1,
     "вопрос по документации проекта"),
    ("git", re.compile(r"\bgit\b", 0), None, 0, "история и диффы: у индекта такого глагола нет"),
    ("запуск", re.compile(r"\b(go test|go build|go vet|systemctl|node --test|npm|pytest)\b", 0),
     None, 0, "исполнение кода - не работа индекса"),
]

# Идентификатор кода: camelCase, snake_case или имя Go с заглавной. Обычные слова и
# служебные токены вырезает STOPLIST, а имя, всплывшее в трети вызовов сессии, - это
# слово проекта (pibot, openspec), не символ: оно в COUNT_CAP.
IDENT = re.compile(r"\b(?:[a-z]+(?:[A-Z][a-z0-9]+)+|[a-z][a-z0-9]*(?:_[a-z0-9]+)+|[A-Z][a-z0-9]{3,})\b")
STOPLIST = {"openspec", "jsonl", "json", "grep", "tail", "head", "python", "node", "bash", "true",
            "false", "None", "http", "https", "systemctl", "journalctl", "offset", "limit",
            "command", "CHANGELOG", "README", "NOTES", "SKILL", "TODO", "FIXME", "golang"}
LOOKUP = ("bash", "Bash", "read", "Read")
SRC = (".go", ".js", ".mjs", ".ts", ".py", ".sh", ".c", ".cc", ".h", ".rs")
SKIP_DIR = ("/openspec/", "/.git/", "/node_modules/", "/testdata/")


def repo_names(repo):
    """Вселенная имён: символы, которые индекс этого репозитория знает сам.

    Ходьба пешком считается по тем именам, на которые индекс уже есть ответ: иначе в
    статистику попадают слова из прозы и путей, а это не то, что глагол заменяет.
    """
    import json as _json
    cli = os.path.expanduser("~/.local/bin/ripwire")
    try:
        out = subprocess.run([cli, repo, "--metrics", "--top-k=20000", "--json"],
                             capture_output=True, text=True, timeout=600)
        doc = _json.loads(out.stdout)
        names = set()
        for entry in doc.get("r", []):
            for sym in entry.get("s", []):
                nm = sym.get("n")
                if nm:
                    names.add(nm)
        if names:
            print(f"  вселенная из индекса: {len(names)} символов")
            return names
    except Exception as exc:
        print(f"  индекс не ответил списком символов ({exc}), перехожу на разбор исходников")
    names = set()
    for root, dirs, files in os.walk(repo):
        if any(d in root for d in SKIP_DIR):
            continue
        dirs[:] = [d for d in dirs if d not in (".git", "node_modules")]
        for fn in files:
            if not fn.endswith(SRC):
                continue
            try:
                text = open(os.path.join(root, fn), encoding="utf-8", errors="replace").read()
            except OSError:
                continue
            names.update(IDENT.findall(text))
    return names


def classify(name, args):
    """Одно намерение на вызов, по названию правила из RULES."""
    if name in ("read", "Read"):
        has_window = any(k in args for k in ("offset", "limit", "start_line", "end_line"))
        return "read_область" if has_window else "read_файл_целиком"
    if name not in ("bash", "Bash", "shell"):
        return None
    cmd = args.get("command") or args.get("cmd") or ""
    for code, rx, _verb, _after, _why in RULES:
        if rx and rx.search(cmd):
            if code == "grep_имя" and re.search(r"[\"'][^\"']{0,20}[ .,()\"']{1}", cmd):
                return "grep_буква"
            return code
    return "прочее"


def main():
    repo = os.path.abspath(os.environ.get("REPO", "."))
    prefixes = tuple(a for a in sys.argv[1:] if not a.startswith("--"))
    proj = next((a[10:] for a in sys.argv[1:] if a.startswith("--project=")), "")
    files = [f for f in sorted(glob.glob(SESSIONS))
             if (not prefixes or any(p in os.path.basename(f) for p in prefixes))
             and (not proj or proj in f)]
    names = repo_names(repo)
    print(f"репозиторий: {repo} - имён в исходниках: {len(names)}, сессий под фильтром: {len(files)}")
    calls = collections.Counter()          # намерение -> сколько раз
    per_name = collections.Counter()       # имя символа -> сколько вызовов по нему
    per_code = collections.defaultdict(collections.Counter)  # имя -> намерение -> сколько
    examples = collections.defaultdict(list)
    dist = collections.Counter()           # вызовов на имя -> таких имён
    sessions_with = 0
    for path in files:
        records = atu.call_records(path)
        if not records:
            continue
        seen = collections.Counter()
        for name, args in records:
            code = classify(name, args)
            if code:
                calls[code] += 1
            if name not in LOOKUP:
                continue
            text = (args.get("command") or args.get("cmd") or "") + " " + str(args.get("path") or "")
            for tok in set(IDENT.findall(text)):
                if tok in STOPLIST or tok not in names:
                    continue
                seen[tok] += 1
                if code:
                    per_code[tok][code] += 1
                if len(examples[tok]) < 3:
                    examples[tok].append(" ".join(text.split())[:140])
        cap = max(3, len(records) // 3)
        for tok, n in seen.items():
            if n > cap or n < 2:
                continue
            per_name[tok] += n
            dist[n] += 1
        sessions_with += 1

    print(f"сессий разобрано: {len(files)}, с вызовами: {sessions_with}")
    print("\n=== намерения в обычных вызовах (где нас могут ждать) ===")
    for code, n in calls.most_common():
        verb, after, why = next(((v, a, w) for c, _r, v, a, w in RULES if c == code), ("-", 0, code))
        saved = n - (n * after) if after else 0
        print(f"  {code:16} {n:6} вызовов   глагол: {str(verb):12} осталось бы {'' if after else '-':>4}  {why}")
    print("\n=== вызовов на одно имя символа (распределение по всем сессиям) ===")
    for n in sorted(dist):
        print(f"  {n:2} вызовов на имя: {dist[n]:5} имён")
    spent = sum(per_name.values())
    print(f"  имён с двумя и более вызовами: {len(per_name)}, вызовов на них: {spent}, "
          f"по одному вызову на имя: {len(per_name)} -> экономия {spent - len(per_name)}")
    print("\n=== верхние имена: чем оплачено и отвечает ли индекс одним вызовом ===")
    cli = os.path.expanduser("~/.local/bin/ripwire")
    for sym, n in per_name.most_common(6):
        kinds = ", ".join(f"{c}={k}" for c, k in per_code[sym].most_common(4)) or "-"
        print(f"  {sym} - {n} обычных вызовов [{kinds}]")
        for line in examples.get(sym, [])[:2]:
            print(f"     {line}")
        try:
            out = subprocess.run([cli, repo, f"--defs={sym}", "--json"],
                                 capture_output=True, text=True, timeout=60)
            body = out.stdout
            if out.returncode != 0:
                print(f"     индекс молчит: rc={out.returncode} {(out.stderr or '').strip()[:120]}")
                continue
            try:
                import json as _json
                doc = _json.loads(body)
                rows = (doc.get("names") or [{}])[0].get("rows") or []
                row = rows[0] if rows else {}
                verdict = (f"один вызов закрывает имя: {row.get('n')} в {row.get('p')} "
                           f"(всего определений {doc.get('names',[{}])[0].get('defs')}, вызовов вместо {sum(1 for _ in rows)} вариантов на выбор)")
            except Exception:
                verdict = f"rc={out.returncode} вывод {len(body)} б"
            print(f"     индекс одним вызовом: {len(body)} б -> {verdict}")
        except Exception as exc:
            print(f"     индекс не вызван: {exc}")

    print("\n=== чего ripwire уже умеет, а у нас глагола нет (--help) ===")
    mod = os.path.join(HERE, "..", "agent-extensions", "repo-index-core.js")
    covered = set()
    try:
        out = subprocess.run(["node", "-e",
                              "const c=require(process.argv[1]);console.log(Object.values(c.READ_VERBS).map(v=>v.flag).join('\\n'))",
                              mod], capture_output=True, text=True, check=True).stdout
        covered = {ln.strip() for ln in out.splitlines() if ln.strip()}
    except Exception as exc:  # не роняем замер из-за модуля
        print("  модуль не прочитан:", exc)
    help_text = subprocess.run([os.path.expanduser("~/.local/bin/ripwire"), "--help"],
                               capture_output=True, text=True).stdout
    missing = []
    for m in re.finditer(r"^\s+(--[a-z0-9][a-z0-9-]*)(?:\[?=[^\]]*\]?)?\s\s+(.+)$", help_text, re.M):
        flag, desc = m.group(1), m.group(2).strip()
        if flag not in covered and len(desc) > 12:
            missing.append((flag, desc))
    print(f"  не покрыто глаголами: {len(missing)} флагов из ~{len(re.findall(r'^\\s+--', help_text, re.M))}")
    for flag, desc in missing[:40]:
        print(f"  {flag:26} {desc[:118]}")


if __name__ == "__main__":
    main()
