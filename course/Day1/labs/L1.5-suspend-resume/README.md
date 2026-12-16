# L1.5 — Suspend and resume

Ukrainian: [README.uk.md](README.uk.md). Needs: the Session from [L1.4](../L1.4-hello-agent/README.md).

## Goal

See that the sandbox of a Session is suspended when a turn ends and resumed by the next message, and say what survives: **the conversation and durable data yes, process memory no**.

## What happens

- "Idle" is a task boundary, not a timer. When a turn ends, kagent **suspends** the Actor and Substrate stores a snapshot in the bucket `ate-snapshots`. The worker is free for another Session.
- The Session stays `RUNTIME_STATE_READY` the whole time. The next message resumes the Actor on a worker. There is no command to suspend or resume a Session yourself.
- The conversation history is in PostgreSQL (`kagent-pg`), not in the process.
- Use the word **Suspend** for this. **Pause** is another, local snapshot operation (GLOSSARY).

## Steps

1. In a second terminal start the observer with the `SESSION_ID` from L1.4. It only reads:
   ```bash
   ./observe.sh <SESSION_ID>
   ```
2. In the first terminal, from `course/platform`:
   ```bash
   task chat SESSION=<SESSION_ID> TASK="What word did I ask you to remember?"
   ```
   Without Task: `./bootstrap/kagent-cli.sh agent invoke --session <SESSION_ID> --task "..." --stream`.
3. Watch the observer during the turn and for the seconds after it.
4. Wait a minute and ask again: `TASK="Repeat it once more."` Note how long the answer takes.
5. Write down: which part of the answer came from PostgreSQL, and what would be lost if the agent had kept the word only in a Go variable?

## Expected output

```
21:49:45  ACTOR_STATE_SUSPENDED worker: <none>
21:49:48  ACTOR_STATE_SUSPENDED worker: <none>
21:49:51  ACTOR_STATE_RESUMING worker: kagent/kagent-default-7965d96fb5-nhq7r
21:49:54  ACTOR_STATE_SUSPENDED worker: <none>
```

The agent answers "pelican" both times. A whole turn, resume included, took 2 to 3 seconds, so the observer catches the Actor on a worker for one line or none; between turns it is `ACTOR_STATE_SUSPENDED` with no worker.

## Checkpoint

A note of three lines: what the observer showed around a turn, how long the turn after the pause took, and one thing that survives a suspend and one that does not.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `no Actor yet` on every line | Wrong Session id, or another cluster: `CLUSTER=<name> ./observe.sh <SESSION_ID>`. `kubectl ate get actors -a kagent --context kind-platform` lists all Actors |
| You never see `RESUMING` or `RUNNING` | The turn was shorter than the 3 seconds between two lines. Ask for a longer answer |
| The agent forgets "pelican" | Another Session id. A Session keeps its history; a new Session starts empty |
