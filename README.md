# yandex-music-downloader (Go)

Go-версия [yandex-music-downloader](https://github.com/llistochek/yandex-music-downloader). Реализует полный
паритет с Python-версией: те же флаги, значения по умолчанию, правила
построения путей, имена файлов, теги, сообщения и коды возврата.

## Сборка

Требуется Go 1.23+ (проверено на Go 1.26).

```sh
go build -o ymd ./cmd/ymd
./ymd --help
```

Кросс-сборка:

```sh
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o ymd-linux-amd64   ./cmd/ymd
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o ymd-linux-arm64   ./cmd/ymd
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o ymd-darwin-arm64  ./cmd/ymd
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o ymd-windows-amd64.exe ./cmd/ymd
```

## Docker

Из корня репозитория:

```sh
docker build -t ymd app_go
docker run --rm -v "$PWD/music:/downloads" ymd --help
```

## Использование

Флаги полностью совпадают с Python-версией, см. корневой README.
Примеры:

```sh
./ymd --token "<Токен>" --quality 2 --url "https://music.yandex.ru/artist/208167"
./ymd --token "<Токен>" --quality 1 --lyrics-format lrc --url "https://music.yandex.ru/album/294912"
./ymd --token "<Токен>" --url "https://music.yandex.ru/album/11644078/track/6705392"
```

`--add-lyrics` и `--debug` скрыты из `--help`, как и в Python-версии.
`--tries 0` означает бесконечные повторы; 401/403 не повторяются,
остальные статусы, сетевые ошибки и таймауты повторяются.

## Паритет

Сохранены, в частности:

- десять плейсхолдеров `--path-pattern` и порядок их замены;
- баг-совместимые `"None"` в путях, `#year` и `#number-padded`;
- юникодный санитайзинг (кириллица сохраняется, combining marks
  заменяются на `_`), обрезка компонентов до 250 байт;
- `--unsafe-path`, абсолютный `--path-pattern`, `--skip-existing`;
- `--cover-resolution original`, обложки `cover.jpg`/`cover.png` и
  кэш встроенных обложек по `album.id`;
- `--lyrics-format lrc|text`, `--add-lyrics` с предупреждением;
- теги MP3 (ID3v2.4), FLAC (Vorbis + PICTURE), M4A (`ilst`) с
  `--compatibility-level 0/1`;
- дата релиза в UTC, `--embed-cover`, `--delay`, ретраи и коды
  возврата.

## Отличия и ограничения

- Аудио буферизуется в памяти, как в Python-версии; параллельной
  загрузки нет.
- Байты файлов не совпадают с mutagen: порядок кадров и padding
  другие. Значения тегов проверены чтением через mutagen.
- Для M4A без `udta/meta/ilst` используется собственный сидер,
  который добавляет минимальную цепочку и патчит `stco/co64`.
  Файлы с `ilst` переписываются без этого шага.
- `flag` не поддерживает сокращения argparse (`--qual`), но все
  полные флаги, `--flag=value`, `--flag value` и `-u` работают.
- Разбор `--url` для плейлистов повторяет текущую Python-версию: из
  `/users/<owner>/playlists/<kind>` берётся только `<kind>`. Для
  надёжности используйте `--playlist-id <owner>/<kind>`.
- На Windows семантика путей с дисками/UNC приближена к `pathlib`;
  основные платформы — darwin/linux.

## Зависимости

- Go standard library.
- [`github.com/cabbagekobe/tunetag v0.2.3`](https://github.com/cabbagekobe/tunetag)
  (MIT) — чтение/запись ID3v2/ID3v1, FLAC и MP4/M4A тегов.

## Тесты

```sh
go vet ./...
go test ./...
```

Интеграционные тесты публичных эндпоинтов (без токена):

```sh
go test -tags=integration ./internal/ym -run TestPublicCatalogEndpoints -v
```

Проверка с реальным токеном (опционально):

```sh
YANDEX_MUSIC_TOKEN="<Токен>" go test -tags=integration ./internal/ym -run TestAuthenticatedFileInfo -v
```

Проверка тегов на реальном M4A (опционально, вывод читается mutagen):

```sh
YMD_REAL_M4A="/path/to/source.m4a" \
YMD_REAL_M4A_OUT="$PWD/.tmp/out.m4a" \
YMD_REAL_COVER="/path/to/cover.jpg" \
go test ./internal/tagger -run TestRealM4AOptIn -v
```
