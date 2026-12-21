<div align="center">

# 🧠 LeetCode Practice

**Data structures, algorithms and SQL problems, solved in Python and Go and organized by pattern.**

[![Python](https://img.shields.io/badge/Python-3.10-3776AB?style=for-the-badge&logo=python&logoColor=white)](dsa/python)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](dsa/golang)
[![MySQL](https://img.shields.io/badge/MySQL-4479A1?style=for-the-badge&logo=mysql&logoColor=white)](sql/mysql)
[![LeetCode](https://img.shields.io/badge/LeetCode-mithran--codes-FFA116?style=for-the-badge&logo=leetcode&logoColor=black)](https://leetcode.com/u/mithran-codes/)

![Problems](https://img.shields.io/badge/DSA_problems-200%2B-success?style=flat-square)
![Solutions](https://img.shields.io/badge/solution_files-330%2B-blue?style=flat-square)
![SQL](https://img.shields.io/badge/SQL_problems-27-informational?style=flat-square)
![Topics](https://img.shields.io/badge/topics-19-orange?style=flat-square)
![NeetCode 250](https://img.shields.io/badge/NeetCode_250-182%2F250-blueviolet?style=flat-square)

</div>

---

## 📌 About

This repository is where I practise coding interview problems. I work through problems one **pattern** at a time, roughly following the [NeetCode 150](https://neetcode.io/practice) roadmap, so the solutions are grouped by technique rather than by problem number.

What's in it:

- 🐍 **Two languages.** Most problems are solved in **Python** and **Go**. Writing the same algorithm twice shows how the idioms differ: Python's `collections` and `heapq`, Go's slices, structs and `container/heap`.
- 📝 **Self-contained files.** Each file opens with the problem statement, examples and constraints, so it can be read on its own.
- 🔁 **More than one approach where it helps.** Some problems have several versions, such as brute force, top-down memoization and bottom-up DP (for example [House Robber](dsa/python/1D-DynamicProgramming/house-robber), [0/1 Knapsack](dsa/python/1D-DynamicProgramming/01-knapsack) and [Kadane's](dsa/golang/Greedy/kadanes)).
- 🎨 **Diagrams.** Some problems have [Excalidraw](https://excalidraw.com) sketches of the recursion tree or state space.
- 🃏 **Spaced repetition.** An [Anki deck](dsa/anki/neetcode-150-beginner-hints.csv) with one-line hints for 150 problems, for revision.

---

## 📊 Coverage by Topic

| # | Topic | Problems | 🐍 Python | 🐹 Go |
|:-:|:------|:--------:|:--------:|:-----:|
| 1 | Arrays & Hashing | 24 | [10](dsa/python/ArraysAndHashing) | [23](dsa/golang/ArraysHashing) |
| 2 | Two Pointers | 13 | [6](dsa/python/TwoPointer) | [13](dsa/golang/TwoPointer) |
| 3 | Sliding Window | 8 | [8](dsa/python/SlidingWindow) | [6](dsa/golang/SlidingWindow) |
| 4 | Stack | 10 | [8](dsa/python/Stack) | [8](dsa/golang/Stack) |
| 5 | Binary Search | 14 | [10](dsa/python/BinarySearch) | [12](dsa/golang/BinarySearch) |
| 6 | Linked List | 16 | [15](dsa/python/LinkedList) | [12](dsa/golang/LinkedList) |
| 7 | Trees | 22 | [22](dsa/python/Trees) | [13](dsa/golang/Trees) |
| 8 | Heap / Priority Queue | 7 | [7](dsa/python/Heap-PriorityQueue) | [7](dsa/golang/Heap-PriorityQueue) |
| 9 | Backtracking | 11 | [9](dsa/python/Backtracking) | [2](dsa/golang/BackTracking) |
| 10 | Tries | 4 | [4](dsa/python/Tries) | [3](dsa/golang/Tries) |
| 11 | Graphs | 14 | [14](dsa/python/Graphs) | [13](dsa/golang/Graphs) |
| 12 | Advanced Graphs | 6 | [4](dsa/python/AdvancedGraphs) | [6](dsa/golang/AdvancedGraphs) |
| 13 | 1-D Dynamic Programming | 15 | [13](dsa/python/1D-DynamicProgramming) | [8](dsa/golang/1D-DynamicProgramming) |
| 14 | 2-D Dynamic Programming | 13 | [5](dsa/python/2D-DynamicProgramming) | [12](dsa/golang/2D-DynamicProgramming) |
| 15 | Greedy | 10 | [8](dsa/python/Greedy) | [10](dsa/golang/Greedy) |
| 16 | Intervals | 7 | [6](dsa/python/Intervals) | [7](dsa/golang/Intervals) |
| 17 | Math & Geometry | 8 | [1](dsa/python/MathAndGeometry) | [8](dsa/golang/MathAndGeometry) |
| 18 | Bit Manipulation | 7 | [1](dsa/python/BitManipulation) | [7](dsa/golang/BitManipulation) |
| 19 | Sorting | 3 | – | [3](dsa/golang/Sorting) |
| | **Total** | **212** | | |

> 💡 A problem counts once even when it's solved in both languages or with several approaches.

### 🛣️ NeetCode 250 Roadmap

<div align="center">

<img src="assets/neetcode-roadmap.png" alt="NeetCode 250 roadmap progress: 182 of 250 solved (49/60 Easy, 112/155 Medium, 21/35 Hard)" width="850">

<sub>NeetCode 250 progress as of December 2026: <b>182 / 250 solved</b> (49 Easy · 112 Medium · 21 Hard)</sub>

</div>

---

## 🗺️ Annotated Problem Index

The **[DSA index](dsa/README.md)** lists the problems by topic. Each entry has:

- a difficulty marker: 🟩 Easy · 🟧 Medium · 🟥 Hard
- a link to the original problem
- a **one-line summary of the key insight**, written as a quick revision note
- links to the Python and Go solutions

```text
🟧 Longest Consecutive Sequence
   Convert nums to a set. For each number, check if num-1 is present (indicating
   the start of a sequence). If not, walk num+1, num+2… and track the longest run.
   → python | go
```

The annotated entries so far: **28 Easy · 93 Medium · 17 Hard**.

---

## 🗄️ SQL

[`sql/mysql`](sql/mysql) holds **27 MySQL solutions** from LeetCode's [Top SQL 50](https://leetcode.com/studyplan/top-sql-50/) study plan. They cover joins (inner, left and self joins), aggregation with `GROUP BY` / `HAVING`, date arithmetic, subqueries and conditional logic.

---

## 🧩 Patterns Practised

<table>
<tr>
<td valign="top">

**Core techniques**
- Hashing & frequency counting
- Two pointers / fast & slow pointers
- Sliding window (fixed & variable)
- Monotonic stack
- Binary search on answer space
- Prefix sums & 2-D prefix sums

</td>
<td valign="top">

**Trees & graphs**
- DFS / BFS (recursive & iterative)
- BST properties & in-order traversal
- Topological sort
- Union-Find (disjoint set)
- Dijkstra, Prim's, Kruskal's
- Tries for prefix search

</td>
<td valign="top">

**Optimization**
- Top-down memoization
- Bottom-up tabulation
- 0/1 & unbounded knapsack
- Greedy & Kadane's algorithm
- Backtracking with pruning
- Heaps for top-K & scheduling

</td>
</tr>
</table>

---

## 📁 Repository Structure

```text
leetcode-practice/
├── assets/                # Images used in this README
├── dsa/
│   ├── README.md          # Annotated problem index with key insights
│   ├── python/            # Python solutions, one folder per topic
│   ├── golang/            # Go solutions, one folder per topic
│   ├── anki/              # Spaced-repetition flashcard deck (NeetCode 150)
│   └── concepts/          # Notes on core concepts (e.g. tree traversals)
└── sql/
    ├── README.md          # Study plans & references
    └── mysql/             # MySQL solutions
```

---

## ▶️ Running a Solution

Each solution is a single file with no dependencies beyond the standard library.

```bash
# Python
python3 dsa/python/ArraysAndHashing/two-sum.py

# Go
go run dsa/golang/ArraysHashing/two-sum.go
```

---

<div align="center">

**Let's connect:** [LeetCode](https://leetcode.com/u/mithran-codes/) · [GitHub](https://github.com/mithran-codes)

⭐ If you find this repo useful for your own prep, consider giving it a star!

</div>
