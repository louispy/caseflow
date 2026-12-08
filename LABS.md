# Lab missions

Work in pairs. The **driver** talks to the agent. The **navigator** reads every
plan and every change, and says "go" or "not yet." Swap after each mission.

Before you start: `make run`, open http://localhost:8080, look around.

---

## Mission 1: Onboard (30 min)

You just joined the team. There are no docs, and the agent doesn't know this code either.

**Do:** Ask the agent to explore the repo, then write a `CLAUDE.md` with the
conventions the code follows.

> Explore this repo and explain how it's organised and what conventions the
> code follows. Don't change any files.

**Done when:** `CLAUDE.md` is about one page and lists at least 5 conventions.

---

## Mission 2: Build a feature (45 min)

Operations wants a ticket opened automatically when a parcel stops moving.
Read [TASK-1](tasks/TASK-1-stuck-parcel-alert.md).

**Do:** Plan first, code second.

> Read tasks/TASK-1. Give me a plan: files, logic, and test cases.
> Don't write code until I approve.

Review the plan, push back at least once, then say go.

**Done when:** every box in TASK-1 is ticked.

---

## Mission 3: Make a skill (30 min)

You'll open an MR for every change you make. Writing the description is the
same job every time, so teach the agent to do it.

**Do:** Write `.claude/skills/mr-description/SKILL.md`. It should tell the agent:
- what sections your MR description has,
- where to get each part (the diff, the task file, `make check` output),
- what to leave out.

Then run it on your Mission 2 changes:

> Use the mr-description skill for my changes.

If the result is wrong, **fix the skill, not the text**, and run it again.

**Done when:** the skill gives an MR description you'd actually paste.

---

## Mission 4 (optional): Teach the agent to add alerts (30 min)

An **alert** is code in the app that finds parcels with one kind of problem and
opens a ticket for each. You built one in Mission 2 (stuck parcels). Ops and
Finance will keep asking for more, and every new alert is built the same way.

**Do:** Write `.claude/skills/add-alert/SKILL.md`: the steps the agent should
follow to add **any** new alert in this codebase. Look back at what the agent
did in Mission 2.

Then start a **fresh** agent session and build [TASK-2](tasks/TASK-2-cod-mismatch-alert.md)
using only the skill:

> Use the add-alert skill to do tasks/TASK-2.

If the result is wrong, **fix the skill, not the code**, and run it again.

**Done when:** after **Reset data** and **Find problem parcels**, CF1008 has an
open `cod-mismatch` ticket, and every box in TASK-2 is ticked.
