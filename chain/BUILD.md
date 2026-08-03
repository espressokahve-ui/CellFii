# MIHENK / DDCCOS — Cosmos app-chain (Faz 1 çekirdeği)

Bu paket, tarifnamenin **Closed Supply Allocation Engine (1000)** çekirdeğini bir
Cosmos SDK modülü olarak kurar ve **korunum invariant'ını** (Invariant 1) zincir
seviyesinde zorlar.

```
mihenk-appchain/
  x/closedsupply/
    types/pools.go        # saf çekirdek (bağımlılıksız, TEST EDİLDİ)
    types/pools_test.go   # 200k fuzz dahil — invariant hiçbir dizide bozulmaz
    keeper/keeper.go      # SDK v0.50 sarmalayıcı + crisis'e bağlı invariant
```

`pools.go` + `pools_test.go` hiçbir dış bağımlılık kullanmaz; `keeper.go` yalnız
Ignite ile kurulmuş bir zincir içinde derlenir.

## 1) Zinciri kur (Ignite)

```bash
# Ignite CLI (Go 1.22+ gerekir)
curl https://get.ignite.com/cli! | bash

ignite scaffold chain mihenk --address-prefix mihenk
cd mihenk

# Modülü ve mesajları kur (boilerplate + proto Ignite tarafından üretilir)
ignite scaffold module closedsupply
ignite scaffold message reserve             participant:string amount:string --module closedsupply
ignite scaffold message allocate-reserved   participant:string cell:string amount:string --module closedsupply
ignite scaffold message allocate-recovered  cell:string amount:string --module closedsupply
ignite scaffold message buyback             cell:string amount:string --module closedsupply
ignite scaffold message cancel-reservation  participant:string amount:string --module closedsupply
```

Sonra üretilen stub'ların yerine bu paketteki `types/pools.go` ve `keeper/keeper.go`
dosyalarını koy; her msg handler'ı `types/pools.go`'daki ilgili geçişi çağırır
(guard-then-move kalıbı — hepsi aynı).

## 2) Invariant'ı crisis modülüne bağla

`app/app.go` içinde modül kaydından sonra:

```go
closedsupplykeeper.RegisterInvariants(app.CrisisKeeper, app.ClosedSupplyKeeper)
```

`config.yml` (veya genesis) ile her blokta kontrol:

```yaml
# crisis invariant'ı her blokta çalıştır (üretimde periyodik yapılabilir)
crisis:
  invariant_check_period: 1
```

Artık `Σ pools + Σ reserved + Σ allocated ≠ TotalSupply` olursa **zincir durur** —
kapalı arzın makinece doğrulanabilir garantisi budur.

## 3) Çalıştır

```bash
ignite chain serve        # yerel tek-düğüm devnet
# çekirdek mantığı bağımsız test etmek için:
go test ./x/closedsupply/types/... -count=1 -v
```

---

## Tarifnamenin geri kalanının Cosmos-native karşılığı

Cosmos'u seçmenizin asıl kazancı: EVM'de elle kurmanız gereken çok şey burada
protokol seviyesinde hazır.

| Tarifname | Cosmos karşılığı |
|---|---|
| Distributed Transaction & Consistency Engine (1400) | Zincirin kendisi: blok = deterministik sıralama + atomik state geçişi (revert=rollback) |
| Invariant 1–6 (makinece doğrulanabilir) | `RegisterInvariants` + **crisis** modülü — ihlalde zincir durur |
| Event Registry (1210) + kriptografik zincir (İstem 83) | Tendermint blok/işlem hash zinciri + event log; app-hash her blokta durumu bağlar |
| Governance (1100), katılımcı oylaması | **x/gov** (yerleşik oylama); operatör onayı = x/group / multisig authority |
| Adaptive Expansion → yeni hücre önerisi (1300) | Yeni hücre = **gov proposal**; geçerse hücre instantiate edilir (veya yeni zone açılır) |
| İmzalı skor/NAV/graduation girdisi (İstem 85, [0139]) | Authority hesabıyla imzalı **Msg** (değer + fonksiyon-versiyon-id) → event'e fact olarak yazılır; oracle modülü opsiyonel |
| L-Score / AI (400, 1120) — off-chain | Backend hesaplar, imzalı Msg ile zincire yazar (konsensüste ML koşulmaz) |

### Hücre izolasyonu: tek zincir mi, hub-and-spoke mu

- **Faz 1–3 (önerilen):** tüm hücreler tek app-chain'de `x/mcc` kayıtları. Seri
  işlenir → 1400 bedava, en basit. EVM'deki "kontrat instance'ı" ile aynı model.
- **Ölçek (gerçek dağıtık vizyon):** her hücre (veya shard) **kendi zone'u**, IBC ile
  bağlı. Kritik nokta: ICS-20'nin escrow+voucher modeli aslında kapalı arzı
  **korur** — kaynakta escrow edilen SOLO ile hedefteki voucher toplamı sabittir.
  Yani "global arz = hub-escrow + tüm spoke-voucher'lar" olarak tanımlarsanız
  korunum interchain genelinde bozulmadan kalır. Temiz kalıp: **Allocation Hub**
  zone'u tek global SOLO kaydının sahibidir; hücre zone'ları tahsisleri IBC ile
  alır. Hub global invariant'ı, spoke'lar yerel invariant'ı zorlar.

### Determinizm kısıtları (Cosmos zorunlu)

Konsensüs state'inde: **float yok** (NAV/prim matematiği `math.LegacyDec` sabit
nokta), map iterasyonlarında **sıralı gezinme**, tüm işlemler gaz-ölçümlü.
Tarifnamenin determinizm iddialarıyla örtüşür ama protokol de bunu dayatır.

### Alternatif: CosmWasm (Rust)

Go modülü yerine kontrat isterseniz **x/wasm + CosmWasm**. Kazanç: taşınabilir
kontratlar, hızlı iterasyon. Kayıp: modül seviyesi invariant/crisis çerçevesi
(invariant'ı kontrat içinde zorlarsınız). Faz 1 için **native SDK modülü (Go)**
öneriyorum — invariant framework + x/gov + determinizm uyumu bu yolda en güçlü.

---

## Sonraki fazlar (özet)

2. Cell Demand Interface (giriş portu) + reserved escrow + birincil sıra
3. Off-chain Buffer + L-Score + Graduation → imzalı graduation Msg'leri + indexer
4. Solo+ Pazaryeri + Value Realization + NAV oracle + settlement'ta solvency invariant
5. Shield + Stability Reserve (NAV-çıpalı) + Redemption Gate
6. Çok hücre / hub-and-spoke (IBC) + Cellular Index + Adaptive Expansion (gov)
7. Investment Fund Interface + Isolated Fund Ledger + RWA custody
