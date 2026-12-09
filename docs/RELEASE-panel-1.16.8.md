<!-- release-channel: prerelease -->

# WhiteDNS Server Management 1.16.8

- هستهٔ سرور Soar به Lantern v0.2.6 به‌روزرسانی شد. زمان انتظار برای پاسخ‌های دیررس تطبیقی است و هسته برای TLS ClientHello دیررس روی پورت ۴۴۳ می‌تواند اتصال تازه‌ای به مقصد باز کند.

### نصب پیش‌انتشار

روی سروری که پنل با systemd نصب شده، این دستور را اجرا کنید.

```bash
sudo /usr/local/bin/soar-panel maintenance --action update --version 1.16.8
```

برای Docker Compose، دستور زیر را در پوشهٔ نصب اجرا کنید.

```bash
SOAR_PANEL_VERSION=1.16.8 docker compose up -d --pull always
```

برای ثابت‌کردن نسخهٔ Docker، مقدار `SOAR_PANEL_VERSION=1.16.8` را در فایل `.env` نصب ذخیره کنید.
