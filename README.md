# Wave data analyzer

Варіант 5. Аналіз висоти морських хвиль у метрах.

Потрібен Go 1.25.1 або новіший. З каталогу проєкту:

```sh
go mod download
go test ./...
go vet ./...
go run . -- help
go run . -- analyze --count 5 --subject "Black Sea" --seed 42
go run . -- analyze --mode online --count 10 --subject "Black Sea" --seed 42 --save new-data.json --report new-online.html
go run . -- analyze --mode offline --input new-data.json --report new-offline.html
go run . -- analyze --mode offline --input examples/dataset.json --json-report waves-report.json
```

Вихідні файли мають бути новими. Шляхи відраховуються від поточного каталогу. Offline не викликає генератор. Вхідний JSON містить schema, variant, sea_area, unit, heights, source, obtained_at та необов’язковий seed. Висоти зберігаються без округлення. Категорії визначаються межами 0,5, 2 та 5 м. Шаблон HTML вбудований у програму через embed.

Параметр `--json-report` задає шлях до окремого звіту в режимі offline. Звіт містить акваторію (`sea_area`), кількість усіх вимірювань (`total_measurements`) і список `waves_over_5m`. Для кожної хвилі понад 5 м вказано номер від 1 у вхідному наборі (`number`) і висоту в метрах (`height`). Якщо таких хвиль немає, список дорівнює `[]`.

Коди завершення зібраної програми: 0 — успіх, 2 — помилка аргументів, 1 — помилка даних або файлів. go run може змінювати код завершення оболонки.

Пакети analyzer, dataset і report відповідають за аналіз, дані та звіти HTML і JSON відповідно.

## Перевірка проєкту

З каталогу проєкту виконайте `go test ./...` та `go vet ./...`. Для відтворюваного прикладу використайте `--seed 42`. Приклад JSON і звіти online/offline розміщено в каталозі `examples`.

### Приклади очікуваної відмови

`examples/invalid/invalid-metadata.json` має непідтримувану версію схеми, а
`examples/invalid/invalid-json.json` містить незавершений JSON. Обидва файли
мають бути відхилені в режимі offline.

```sh
go run . -- analyze --mode offline --input examples/invalid/invalid-metadata.json
go run . -- analyze --mode offline --input examples/invalid/invalid-json.json
```
