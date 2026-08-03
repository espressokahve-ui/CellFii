# MIHENK uygulaması — nereye yüklenir

Bu bir **arka plan sunucusu** (Go, kalıcı süreç, port dinler) — statik dosya
değil. Dolayısıyla:

- ❌ **Netlify / Vercel / GitHub Pages** (PWA demolarınızın olduğu yer): olmaz.
  Bunlar statik/serverless; kalıcı bir `:PORT` sunucusu çalıştırmaz.
- ✅ **Container platformu** (en kolay paylaşılabilir URL): Google Cloud Run,
  Render, Fly.io, Railway. Dockerfile hazır.
- ✅ **VPS** (tam kontrol, ileride node için doğru yol): Hetzner, DigitalOcean,
  AWS EC2 — binary + systemd + (opsiyonel) nginx/Caddy TLS.
- ✅ **Lokal** (sadece görmek): `go run .` → http://localhost:8080

## Seçenek 1 — Google Cloud Run (kaynaktan, Docker gerekmez)

```bash
gcloud run deploy mihenk --source . --region europe-west1 --allow-unauthenticated
```

Cloud Run `$PORT`'u kendisi enjekte eder; uygulama onu okur. Trafik yokken sıfıra
iner (ucuz), HTTPS otomatik.

## Seçenek 2 — Fly.io

```bash
fly launch --now        # Dockerfile'ı algılar, bir uygulama + URL üretir
# sonraki dağıtımlar:
fly deploy
```

## Seçenek 3 — VPS (Hetzner/DO)

```bash
# sunucuda Go 1.22+ kuruluysa:
git clone <repo> && cd mihenk-app
go build -o mihenk .
sudo tee /etc/systemd/system/mihenk.service >/dev/null <<'EOF'
[Service]
Environment=PORT=8080
ExecStart=/opt/mihenk-app/mihenk
Restart=always
[Install]
WantedBy=multi-user.target
EOF
sudo systemctl enable --now mihenk
# TLS + domain için önüne Caddy/nginx reverse-proxy koyun.
```

## Docker ile elle

```bash
docker build -t mihenk .
docker run -p 8080:8080 mihenk        # veya: -e PORT=3000 -p 3000:3000
```

## Önemli uyarılar

- **Durum bellekte.** Uygulama yeniden başlayınca sıfırlanır ve çok-instance'ta
  paylaşılmaz. Bir demo/sunum URL'i için sorun değil; kalıcılık gerekiyorsa bir
  DB ekleyin **veya** gerçek zinciri kullanın.
- **Bu demo, üretim sistemi değil.** Değer tutan, KYC'li, RWA-destekli gerçek
  sistem = **Cosmos zinciri** (önceki turdaki `mihenk-appchain`). O bir PaaS
  "uygulaması" değil, **validator düğüm(ler)i**dir; VPS/bare-metal üzerinde
  `mihenkd start` ile çalışır ve ayrı bir altyapı + operasyon konusudur.
