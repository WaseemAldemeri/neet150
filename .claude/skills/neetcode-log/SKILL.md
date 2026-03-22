---
name: neetcode-log
description: Logs a solved NeetCode 150 problem to Notion — reads your solution from the working directory, analyzes it, and fills in the problem's page with notes.
argument-hint: <problem name, e.g. "Two Sum" or "LRU Cache">
---
# NeetCode Log

When this skill is invoked, find the user's solution in the working directory, analyze it, and update the corresponding LeetCode Vault entry in Notion.

## Notion Database Reference

- **LeetCode Vault** — data source: `collection://74a7dbf6-5a13-40e9-a06a-be8cee48c9e1`

## Steps

1. **Identify the problem** from the user's argument (e.g. `/neetcode-log Two Sum`).

2. **Find the solution file** in the current working directory:
   - Use Glob to search for files matching the problem name (try variations: kebab-case, snake_case, camelCase, with/without problem numbers).
   - Common patterns to try: `**/two-sum*`, `**/two_sum*`, `**/TwoSum*`, `**/1-two-sum*`, etc.
   - If multiple matches, prefer the most recently modified file.
   - If no match found, ask the user to provide the file path.

3. **Read the solution file** using the Read tool.

4. **Find the Notion entry:**
   - Use the Notion `search` tool to find the problem in the LeetCode Vault. Search within `data_source_url: "collection://74a7dbf6-5a13-40e9-a06a-be8cee48c9e1"` for the problem name.
   - Fetch the page to get its current content and properties.

5. **Analyze the solution** and generate notes:
   - **My Solution**: Include the full code in a fenced code block with the correct language tag. Below the code, write 1-2 sentences explaining the approach, and state the time and space complexity (e.g. "O(n) time, O(n) space").
   - **Key Learnings**: 2-4 bullet points covering:
     - The core pattern or technique used (e.g. hash map lookup, two-pointer, sliding window)
     - Any tricky edge cases or gotchas
     - Why this approach works / intuition behind it
   - **High-Yield Points**: 2-3 concise, memorable bullet points optimized for quick interview review. These should be the kind of things you'd want to glance at 5 minutes before an interview.

6. **Update the Notion page:**
   - Use `notion-update-page` with `command: "replace_content"` to fill in the template:
     ```
     ## My Solution
     <code block and explanation>

     ## Key Learnings
     <bullet points>

     ## High-Yield Points
     <bullet points>
     ```
   - Update properties using `notion-update-page` with `command: "update_properties"`:
     - `"Status"` → `"Done"`
     - `"date:Date Solved:start"` → today's date (YYYY-MM-DD)
     - `"date:Date Solved:is_datetime"` → `0`

7. **Confirm** to the user. Example:
   > Logged "Two Sum" (Arrays & Hashing, Easy) — marked as Done.
   > Solution and notes saved to Notion.
