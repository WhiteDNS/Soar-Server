# WhiteDNS Server Management 1.16.9

- هستهٔ Soar به Lantern v0.2.6 به‌روزرسانی شد. زمان انتظار برای پاسخ‌های دیررس تطبیقی است و سرور برای TLS ClientHello دیررس روی پورت ۴۴۳ می‌تواند اتصال تازه‌ای به مقصد باز کند.
- API نسخه‌دار مدیریت حساب‌ها و اشتراک‌ها برای سرویس‌های مدیریت بیرونی در دسترس است.
- مالک ربات تلگرام می‌تواند عضویت در حداکثر پنج کانال یا گروه را برای دریافت کانفیگ رایگان الزامی کند.

### به‌روزرسانی پنل نصب‌شده با systemd

```bash
sudo /usr/local/bin/soar-panel maintenance --action update --version 1.16.9
```

بسته‌های امضاشده برای Linux amd64 و arm64 منتشر می‌شوند. برای Docker Compose، در پوشهٔ نصب اجرا کنید.

```bash
SOAR_PANEL_VERSION=1.16.9 docker compose up -d --pull always
```
