# go-echo-notes

Notes REST API на Go + Echo. CRUD над `Note` (хранение в памяти).

## Эндпоинты

| Метод  | Путь        | Действие                      |
|--------|-------------|-------------------------------|
| GET    | /notes      | список всех заметок           |
| POST   | /notes      | создать заметку               |
| GET    | /notes/:id  | получить одну заметку         |
| PUT    | /notes/:id  | изменить / закрепить          |
| DELETE | /notes/:id  | удалить заметку               |

## Запуск

```bash
go mod tidy
go run main.go
```

## Проверка

```bash
# создать заметку
curl -X POST localhost:3333/notes -H "Content-Type: application/json" -d '{"title":"Идея","content":"Не забыть сделать","pinned":false}'

# посмотреть все заметки
curl localhost:3333/notes

# закрепить (id=1)
curl -X PUT localhost:3333/notes/1 -H "Content-Type: application/json" -d '{"title":"Идея","content":"Не забыть сделать","pinned":true}'

# удалить
curl -X DELETE localhost:3333/notes/1
```
