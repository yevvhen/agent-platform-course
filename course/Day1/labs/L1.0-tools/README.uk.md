# L1.0 — Інструменти

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Що і як встановити: [PREREQUISITES](../../PREREQUISITES.uk.md).

## Мета

Docker працює, і кожен інструмент, потрібний Platform і лабам, має зафіксовану версію. Це перевіряє один скрипт, який лише читає.

## Кроки

1. Встановіть інструменти зі списку в [PREREQUISITES](../../PREREQUISITES.uk.md).
2. Запустіть перевірку. Вона нічого не встановлює:
   ```bash
   ./check-tools.sh          # the same from the repository root or course/platform: task tools
   ```

## Очікуваний вивід

```
--- needed by the Production install ---
docker      ok   Docker version 29.10.1, build c48360f51c
kind        ok   kind v0.33.0 go1.27.1 darwin/arm64
kubectl     ok   Client Version: v1.37.4
git         ok   git version 2.56.1
jq          ok   jq-1.8.2
curl        ok   curl 8.7.1 ...
--- needed for the labs ---
go          ok   go version go1.27.5 darwin/arm64
kubectl-ate ok   /Users/<you>/.local/bin/kubectl-ate
kagent      ok   {"build_date":"2026-11-12","git_commit":"558e3d7","kagent_version":"1.0.1"}
--- optional ---
task        ok   3.55.0
helm        ok   v4.3.3+gcd79a89
target: kind v0.33.0 | kubectl v1.37.x | go >= 1.27.5 | kubectl-ate v1.0.1 | kagent v1.0.1 | task v3.54.0
port     8080 on 127.0.0.1 is free
```

- `kagent` має надрукувати `1.0.1`. Старіший CLI не може говорити з цією Platform; тоді скрипт друкує `WRONG VERSION` і завершується з ненульовим кодом.
- `go` має бути `1.27.5` або новіший: агенти цього курсу написані на Go з ADK.
- `task` і `helm` необов'язкові. Жодна лаба не потребує `helm`: charts рендерить ArgoCD.
- Порт `8080` має бути вільний до L1.1. Після L1.1 скрипт каже, що порт зайнятий, і це правильно.

## Checkpoint

У виводі `./check-tools.sh` немає рядків `MISSING`, `WRONG VERSION` і `TOO OLD`, а код виходу дорівнює `0`.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| `kagent  WRONG VERSION` | Старіший kagent CLI стоїть першим у вашому `PATH`. Запустіть `course/platform/bootstrap/install-kagent-cli.sh` (він встановлює в `~/.local/bin`) і поставте `~/.local/bin` перед текою старого CLI або видаліть старий |
| `kubectl-ate  MISSING` | `course/platform/bootstrap/install-kubectl-ate.sh`, потім перевірте, що `~/.local/bin` є у вашому `PATH` |
| `docker   daemon is NOT running` | Запустіть Docker Desktop або `systemctl start docker` |
| `port 8080 ... is in use` до L1.1 | `lsof -iTCP:8080 -sTCP:LISTEN` показує процес; зупиніть його |
