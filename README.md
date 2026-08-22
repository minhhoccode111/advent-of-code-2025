# Advent Of Code 2025

## Learned Concepts

Each day is a separate Go module. These are the main ideas the puzzles reinforced.

### Day 1: Secret Entrance

- Normalize negative modulo results with `((x % 100) + 100) % 100`.
- Count zero crossings in a rotation with integer division instead of simulating every click.
- Handle the edge case where a left rotation starts exactly at zero.

### Day 2: Gift Shop

- Do not scan huge numeric ranges when the candidates have a known structure.
- Generate repeated-digit IDs from their base pattern, then filter by range.
- Use a set to deduplicate IDs produced by multiple patterns.

### Day 3: Lobby

- Build the largest number greedily, one digit at a time.
- Restrict each search window so enough digits remain to finish the number.
- The same helper solved both part 1 (two digits) and part 2 (twelve digits).

### Day 4: Printing Department

- Scan a grid with eight-directional neighborhood checks.
- Simulate removal in rounds and apply all removals simultaneously.
- Repeat until no cell is removable; the loop bound is the convergence condition.

### Day 5: Cafeteria

- Solve range coverage by sorting intervals and merging overlaps.
- Merge adjacent ranges (`next.start <= current.end+1`) when counting distinct IDs.
- Use `uint64` for totals that exceed 32-bit range.

### Day 6: Trash Compactor

- Parse data by columns, not only by rows.
- In part 2 each column forms one number, so transpose the mental model.
- Generic `reduce` removes duplicated addition and multiplication logic.

### Day 7: Laboratories

- Use BFS with a queue to explore reachable grid cells.
- Use memoized DFS to count distinct timelines in a DAG-like grid.
- Cache answers per `(row, col)` so shared suffixes are computed once.

### Day 8: Playground

- Model connected components with union-find (disjoint set union).
- Sort all point pairs by squared distance; square roots are unnecessary.
- Stop Kruskal-style merging as soon as one component remains.

### Day 9: Movie Theater

- Enumerate point pairs and test whether the rectangle stays inside the polygon.
- Use doubled coordinates for exact integer point-in-polygon and boundary tests.
- Prune rectangles that cannot beat the current best area.

### Day 10: Factory

- Represent indicator lights as a bitmask and button presses as XOR operations.
- Part 1 is a shortest-path BFS over bitmask states.
- Part 2 uses exact rational row reduction and searches the free variables for the smallest non-negative integer solution.

### Day 11: Reactor

- Count paths in a directed graph with memoized DFS.
- Augment the memo key with a bitmask of required devices already visited.
- Use `uint64` because the path count is very large.

### Day 12: Christmas Tree Farm

- Generate all unique rotations and reflections of each shape, then normalize their coordinates.
- Use bitmask rows for fast overlap checks during backtracking.
- Area bounds and block-size checks prune most regions before the exact packing search.

### Cross-cutting Go lessons

- Keep parsing separate from solving so samples and real input share the same code.
- Write table-driven tests from the puzzle examples and edge cases.
- Choose integer widths deliberately: `int64`, `uint64`, `big.Int`, or `big.Rat`.
- Represent memoization keys as comparable structs or fixed-size arrays.
- Trim `\r` and skip blank lines when reading puzzle input.
