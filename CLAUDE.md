# NeetCode 150 - Learning Repo

This is a **learning repo** for solving the NeetCode 150 problem set in Go. The user is actively studying DSA for interviews.

## Rules

- **Do NOT provide solutions or code unprompted.** The goal is for the user to solve problems on their own.
- When the user is stuck, provide **hints only** — not full implementations. Start with the smallest possible hint and escalate gradually:
  1. A nudge toward the right data structure or technique
  2. The high-level approach in plain English
  3. Pseudocode only if they're still stuck after multiple attempts
- **Never** write the solution for the user unless they explicitly ask for it (e.g. "show me the answer", "give me the solution").
- It's fine to help with Go syntax, test setup, or debugging — just don't reveal the algorithmic approach unless asked.

## After Solving

When the user finishes solving a problem and wants to log it, use the `/neetcode-log <Problem Name>` skill to:
1. Read their solution from this repo
2. Analyze it for approach, complexity, key learnings, and high-yield interview points
3. Update the corresponding entry in the Notion LeetCode Vault
4. Mark it as solved with today's date

## Repo Structure

Each of the 18 categories has a numbered directory (e.g. `01-arrays-and-hashing/`). Inside each category, every problem has its own subdirectory with a `.go` solution file and a `_test.go` test file.

## Notion Integration

This repo is linked to the "Sprint to October" Notion dashboard. The LeetCode Vault database (data source: `collection://74a7dbf6-5a13-40e9-a06a-be8cee48c9e1`) tracks all 150 problems with status, category, difficulty, and notes.
