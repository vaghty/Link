# معماری سیستم و مرزهای رشد

## مسیر درخواست

```mermaid
flowchart TD
  Client["مرورگر یا PWA"] --> Edge["ArvanCloud و Nginx"]
  Edge --> SSR["Next.js عمومی و مالک"]
  Edge --> Admin["Next.js مدیریت"]
  Edge --> Go["Go API × N"]
  SSR --> Go
  Admin --> Go
  Go --> PG[("PostgreSQL primary")]
  Go --> R[("Redis مشترک")]
  Go --> Files[("MinIO")]
  PG --> Queue["Outbox و Worker × N"]
  Queue --> Notify["کاوه‌نگار و FCM"]
  Queue --> Pay["بررسی پرداخت"]
  Go --> Pay
```

نقطه شروع یک برنامه ماژولار Go با دو اجرای API و worker است. خواندن و نوشتن دامنه در همین برنامه باقی می‌ماند. مرز هر ماژول قرارداد کاربردی است. ماژول قیمت دسترسی مستقیم به ذخیره‌سازی نوبت ندارد. تغییراتی که باید با هم ثبت شوند در یک Unit of Work هماهنگ می‌شوند.

| ماژول | مالک داده | رخداد اصلی | در خرابی وابستگی |
|---|---|---|---|
| Identity | accounts, sessions, devices | session.revoked | در نبود محدودکننده معتبر صدور کد متوقف و قابل تلاش دوباره است |
| Publishing | businesses, media, posts, rules | page.changed | توقف انتشار جدید وقتی دسترسی یا قوانین قابل تأیید نیستند |
| Catalog | services, offerings, forms | offering.revised | فرم و قیمت قبلی معتبر برای سوابق |
| Scheduling | specialists, hours, exceptions, slots | occupancy.changed | رزرو در نبود primary متوقف می‌شود |
| Requests | requests, proposals | proposal.opened | نگه‌داری ناموفق کل پیشنهاد را برمی‌گرداند |
| Booking | bookings, reviews | booking.confirmed | نمایش موفقیت فقط بعد از commit |
| Commerce | tariffs, orders, attempts, receipts, grants | subscription.extended | وضعیت checking تا تطبیق |
| Delivery | outbox, deliveries | delivery.failed | عقب‌نشینی و صف خطا، اثر تجاری محفوظ |
| Administration | admin_rights, audit | policy.updated | ثبت ناقص ممیزی موجب rollback اقدام حساس است |

## ظرفیت افقی

نمونه‌های API و وب بدون چسبندگی نشست و فایل محلی باشند. ظرفیت را با زمان انتظار صف، p95 و اشباع اتصال تصمیم بگیرید. سقف اتصال هر نمونه از تقسیم بودجه باقی‌مانده پس از رزرو منابع مدیریت، worker و migration بر بیشترین تعداد نمونه هم‌زمان در استقرار به دست می‌آید. مثال آزمایش، سقف ۱۰۰، رزرو ۴۰، شش فرایند API، حداکثر ۱۰ اتصال برای هرکدام است.

تکثیر پردازشگر با اجاره کوتاه و SKIP LOCKED، فراخوانی شبکه بعد از commit اجاره و تصاحب مجدد پس از timeout انجام شود. به ازای هر مقصد و رخداد یک رکورد delivery. اگر مقصد درخواست را گرفته اما رسید از بین رفته است، وضعیت نامعلوم را ثبت و در صورت امکان استعلام کنید. ادعای تحویل دقیقاً یک‌بار در شبکه بیرونی نکنید.

پوسته عمومی، تصاویر نسخه‌دار و فهرست خدمات را از لبه تحویل دهید. مسیرهای خصوصی، پرداخت و ظرفیت از کش مشترک عبور نکنند. کش صفحه با کلید میزبان و نسخه، انقضای حداکثر تا انتهای مجوز و ابطال پس از انتشار، تعلیق و تغییر قانون کنترل شود. برای جلوگیری از نمایش پس از تعلیق، وضعیت انتشار پیش از ارائه نسخه کش‌شده کنترل شود. خواندن از replica فقط برای تحلیل و فهرست‌های قابل تحمل نسبت به تأخیر است. تقسیم آینده بر مبنای bid باید کل معامله نوبت را محلی نگه دارد. یک میزبان Compose تحمل خرابی میزبان را فراهم نمی‌کند.
