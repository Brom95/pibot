# Mermaid npm пакет: что изучено и что из него берётся

Дата замера: после коммита коридорного семейства (fb9933f7).

## Facts из первичных источников

- **Версия**: mermaid 13.0.0 (npm registry, unpacked 16.7 MB, node >= 20, ESM, CLI `mermaid`).
- **Встроенные раскладки**: `layered` (по умолчанию; `dagre` — алиас), `tree`, `compass`, `swimlane`. Optional-пакеты: `@mermaid-js/layout-elk`, `layout-grid`, `layout-tidy-tree` (регистрируются отдельно, дефолт не меняют).
- **Форма стрелок во встроенной layered**: стиль кривой (`curve`: rounded, basis, linear, step, …) и **lineHops** — узлы пересечения можно рисовать прыжком (`arc`), разрывом (`gap`) или убирать (`false`). То есть пересечения mermaid не убирает, а рисует читаемо.
- **ELK-пакет**: names `elk`, `elk.layered`, `elk.stress`, `elk.force`, `elk.mrtree`, `elk.radial`, `elk.box`, `elk.rectpacking`, `elk.sporeOverlap`; конфиг `mergeEdges`, `nodePlacementStrategy` (LINEAR_SEGMENTS и др.). ELK layered — ортогональный роутер с ограничениями портов по сторонам тела.

## Что это значит для нашего роутера

1. **Прямых заимствований нет**: наш Go-роутер со своим гейтом уже держит семейства (ряды, порты, дуги, коридоры, свободный стиль), а ELK — браузерная JS-зависимость; тащить её в pibot значит отдать раскладку чужому коду без нашего гейта.
2. **Идея, стоящая взятия — lineHops**: пересечения рисовать прыжком или разрывом, чтобы схема читалась даже с тридцатью одним пересечением. Это визуальная конвенция поверх нашего роутера, дёшево и не трогает геометрию.
3. **Порт-ограничения ELK подтверждают нашу мерку**: ELK кладёт порты по сторонам тела (side constraints) — ровно то, что наш port sweep пробует перестановками; мерка портов остаётся локальным оптимумом (замер в stands.md).

## Confidence

- High: версия, состав движков, lineHops и elk-имена — первичные источники (registry, официальный docs).
- Medium: внутренности edge routing встроенной layered (control points dagre) — по docs, не по исходникам; для решения это не критично.

## Источники

- https://registry.npmjs.org/mermaid/latest (версия 13.0.0, размер, engines)
- https://mermaid.js.org/config/plugins.html#layouts (таблица раскладок, elk-имена)
- https://mermaid.js.org/intro/syntax-reference.html (curve, frontmatter config)
