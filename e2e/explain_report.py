"""Reads the PostgreSQL log written with auto_explain (JSON plans, log_line_prefix '%m [%p] %a ') from stdin and prints
a report: every distinct query the backend ran, slowest first, with the plan problems worth fixing on year-one data."""
import json, re, sys
from collections import defaultdict

ENTRY = re.compile(r'^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d')
entries, current = [], None
for line in sys.stdin:
    if ENTRY.match(line):
        if current:
            entries.append(current)
        current = [line.rstrip('\n')]
    elif current is not None:
        current.append(line.rstrip('\n'))
if current:
    entries.append(current)

queries = defaultdict(lambda: {'count': 0, 'total': 0.0, 'max': 0.0, 'plan': None})
for entry in entries:
    head = entry[0]
    if ' psql ' in head or 'duration:' not in head or 'plan:' not in head:
        continue
    duration = float(re.search(r'duration: ([\d.]+) ms', head).group(1))
    text = '\n'.join(l[1:] if l.startswith('\t') else l for l in entry[1:])
    try:
        doc = json.loads(text)
    except ValueError:
        continue
    query = ' '.join(doc.get('Query Text', '').split())
    if not query or query.startswith(('BEGIN', 'COMMIT', 'ROLLBACK', 'SET ', 'SHOW ')):
        continue
    q = queries[query]
    q['count'] += 1
    q['total'] += duration
    if duration >= q['max']:
        q['max'], q['plan'] = duration, doc['Plan']


def problems(node, found):
    kind = node.get('Node Type', '')
    rel = node.get('Relation Name', '')
    rows = node.get('Actual Rows', 0) * node.get('Actual Loops', 1)
    removed = node.get('Rows Removed by Filter', 0) * node.get('Actual Loops', 1)
    if kind == 'Seq Scan' and rows + removed > 2000:
        found.append(f'seq scan on {rel} ({rows + removed:,} rows read, {rows:,} kept)')
    elif removed > 5000:
        found.append(f'{kind} on {rel or "?"} discards {removed:,} rows by filter')
    if node.get('Sort Space Type') == 'Disk':
        found.append(f'sort spills to disk ({node.get("Sort Space Used")} kB)')
    if kind == 'Sort' and node.get('Actual Rows', 0) > 5000:
        found.append(f'sorts {node["Actual Rows"]:,} rows ({", ".join(node.get("Sort Key", []))})')
    if kind == 'Nested Loop' and node.get('Actual Rows', 0) > 20000:
        found.append(f'nested loop producing {node["Actual Rows"]:,} rows')
    if node.get('Rows Removed by Index Recheck', 0) > 5000:
        found.append(f'bitmap recheck discards {node["Rows Removed by Index Recheck"]:,} rows on {rel}')
    if kind == 'Aggregate' and node.get('Plans') and node['Plans'][0].get('Actual Rows', 0) > 50000:
        found.append(f'aggregates {node["Plans"][0]["Actual Rows"]:,} rows')
    for child in node.get('Plans', []):
        problems(child, found)
    return found


def tree(node, depth=0, out=None):
    out = [] if out is None else out
    parts = [node.get('Node Type', '')]
    if node.get('Relation Name'):
        parts.append('on ' + node['Relation Name'])
    if node.get('Index Name'):
        parts.append('using ' + node['Index Name'])
    parts.append(f'rows={node.get("Actual Rows", 0)} loops={node.get("Actual Loops", 1)} '
                 f'time={node.get("Actual Total Time", 0):.2f}ms')
    if node.get('Rows Removed by Filter'):
        parts.append(f'removed={node["Rows Removed by Filter"]}')
    for key in ('Index Cond', 'Filter', 'Sort Key', 'Recheck Cond', 'Hash Cond', 'Join Filter'):
        if node.get(key):
            value = node[key] if isinstance(node[key], str) else ', '.join(node[key])
            parts.append(f'{key.lower()}: {value[:160]}')
    out.append('  ' * depth + ' '.join(parts))
    for child in node.get('Plans', []):
        tree(child, depth + 1, out)
    return out


rows = sorted(queries.items(), key=lambda kv: kv[1]['max'], reverse=True)
print(f'REPORT: {len(rows)} distinct queries, {sum(q["count"] for _, q in rows)} runs')
print('REPORT: --- slowest 40 (max ms, runs, avg ms) ---')
for query, q in rows[:40]:
    flags = problems(q['plan'], [])
    print(f'REPORT: {q["max"]:8.2f} {q["count"]:5d} {q["total"] / q["count"]:8.2f}  {query[:150]}'
          + (f'  !! {"; ".join(flags)}' if flags else ''))
print('REPORT: --- every query with a plan problem ---')
n = 0
for query, q in rows:
    flags = problems(q['plan'], [])
    if not flags:
        continue
    n += 1
    print(f'REPORT: #{n} max {q["max"]:.2f} ms, {q["count"]} runs: {"; ".join(flags)}')
    print(f'REPORT:   SQL: {query[:900]}')
    for line in tree(q['plan']):
        print('REPORT:     ' + line)
print(f'REPORT: {n} queries with a plan problem')
print('REPORT: --- the 5 queries with the most total time ---')
for query, q in sorted(queries.items(), key=lambda kv: kv[1]['total'], reverse=True)[:5]:
    print(f'REPORT: total {q["total"]:.1f} ms, {q["count"]} runs, max {q["max"]:.2f} ms: {query[:600]}')
    for line in tree(q['plan']):
        print('REPORT:     ' + line)
