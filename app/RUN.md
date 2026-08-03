# MIHENK — Kapalı Arz Motoru · çalışan uygulama

Bu, tarifnamenin **Closed Supply Allocation Engine (1000)** çekirdeğini gerçek bir
servis olarak koşturan çalışan bir uygulamadır: HTTP JSON API + gömülü web konsolu.
Cosmos `x/closedsupply` modülüyle **birebir aynı motoru** (`engine/pools.go`) kullanır.

## Çalıştır

Tek gereksinim Go 1.22+ (başka bağımlılık yok):

```bash
cd mihenk-app
go run .
# -> http://localhost:8080
```

Testler (200k fuzz dahil):

```bash
go test ./engine/... -count=1 -v
```

## Konsol ne yapar

Tarayıcıda açınca: dört havuz (1010–1040) canlı bakiye, rezervasyonlar (SOLO-) ve
hücre tahsisleri (+ türetilmiş Solo+) tabloları, üstte **toplam arz + INVARIANT
rozeti**, altta **SHA-256 hash-zincirli olay kaydı** ve "Zinciri doğrula".
"Demo senaryosu yükle" tek tıkla tam bir döngü uygular.

## API

| Metot | Yol | Gövde |
|---|---|---|
| GET | `/api/state` | — |
| GET | `/api/events` | — |
| GET | `/api/verify` | — |
| POST | `/api/reserve` | `{participant, amount}` |
| POST | `/api/allocate-reserved` | `{participant, cell, amount}` |
| POST | `/api/buyback` | `{cell, amount}` |
| POST | `/api/allocate-recovered` | `{cell, amount}` |
| POST | `/api/cancel-reservation` | `{participant, amount}` |
| POST | `/api/fund-reserve` | `{amount}` |
| GET | `/api/reset` | — |

`amount` string olarak gönderilir (ör. `"3000000"`).

## Buradan gerçek zincire

Bu uygulama, durumu bellekte (`engine.Ledger`) tutar; yazımları bir mutex ile
seri işler (zincirdeki blok-sıralı yürütmenin karşılığı) ve her işlemden sonra
korunum invariant'ını zorlar. Canlı CometBFT zincirine geçiş mekaniktir:

- `engine.Ledger` (bellek) → **Cosmos SDK keeper** (CometBFT state, collections)
- her-işlem invariant kontrolü → **crisis modülü** (ihlalde zincir durur)
- hash-zincirli olay kaydı → **Tendermint tx logları + app-hash**
- HTTP handler'lar → **Msg handler'lar** (`ignite scaffold message …`)

Zincir tarafı, cosmos-sdk bağımlılıkları gerektirdiği için kendi ortamınızda
kurulur (bkz. önceki turdaki `mihenk-appchain/BUILD.md`). Bu uygulama ise
şimdi, o bağımlılıklar olmadan, aynı motoru çalıştırır.
