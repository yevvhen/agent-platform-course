# L1.5 — Suspend і resume

> Переклад з `README.md` (англійською). Версії, команди та код ідентичні.

English: [README.md](README.md). Потрібно: Session з [L1.4](../L1.4-hello-agent/README.uk.md).

## Мета

Побачити, що sandbox Session призупиняється, коли хід закінчується, і відновлюється наступним повідомленням, і сказати, що переживає це: **розмова і довговічні дані так, пам'ять процесу ні**.

## Що відбувається

- «Idle» — це межа завдання, а не таймер. Коли хід закінчується, kagent робить **Suspend** для Actor, а Substrate зберігає snapshot у bucket `ate-snapshots`. Worker вільний для іншої Session.
- Session увесь час лишається `RUNTIME_STATE_READY`. Наступне повідомлення відновлює Actor на worker. Команди, щоб призупинити чи відновити Session самому, немає.
- Історія розмови лежить у PostgreSQL (`kagent-pg`), а не в процесі.
- Називайте це **Suspend**. **Pause** — це інша, локальна операція зі snapshot (GLOSSARY).

## Кроки

1. У другому терміналі запустіть спостерігач із `SESSION_ID` з L1.4. Він лише читає:
   ```bash
   ./observe.sh <SESSION_ID>
   ```
2. У першому терміналі, з `course/platform`:
   ```bash
   task chat SESSION=<SESSION_ID> TASK="What word did I ask you to remember?"
   ```
   Без Task: `./bootstrap/kagent-cli.sh agent invoke --session <SESSION_ID> --task "..." --stream`.
3. Стежте за спостерігачем під час ходу і кілька секунд після нього.
4. Зачекайте хвилину і запитайте ще раз: `TASK="Repeat it once more."` Занотуйте, скільки триває відповідь.
5. Запишіть: яка частина відповіді прийшла з PostgreSQL і що було б втрачено, якби агент тримав слово лише у змінній Go?

## Очікуваний вивід

```
21:49:45  ACTOR_STATE_SUSPENDED worker: <none>
21:49:48  ACTOR_STATE_SUSPENDED worker: <none>
21:49:51  ACTOR_STATE_RESUMING worker: kagent/kagent-default-7965d96fb5-nhq7r
21:49:54  ACTOR_STATE_SUSPENDED worker: <none>
```

Агент обидва рази відповідає "pelican". Цілий хід разом із resume тривав 2–3 секунди, тож спостерігач застає Actor на worker на один рядок або на жоден; між ходами він у стані `ACTOR_STATE_SUSPENDED` без worker.

## Checkpoint

Нотатка з трьох рядків: що показав спостерігач навколо ходу, скільки тривав хід після паузи, одна річ, що переживає suspend, і одна, що ні.

## Усунення проблем

| Симптом | Що робити |
|---|---|
| `no Actor yet` у кожному рядку | Неправильний id Session або інший кластер: `CLUSTER=<name> ./observe.sh <SESSION_ID>`. `kubectl ate get actors -a kagent --context kind-platform` показує всі Actors |
| Ви ніколи не бачите `RESUMING` чи `RUNNING` | Хід був коротший за 3 секунди між двома рядками. Попросіть довшу відповідь |
| Агент забуває "pelican" | Інший id Session. Session зберігає свою історію; нова Session починається порожньою |
