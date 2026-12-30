# مدل منطقی و آزمون داده

[طرح SQL](schema.sql) · [داده ساختگی](seed.sql) · [آزمون هشت‌اتصالی](check.py) · [خروجی](test-result.txt)

```mermaid
erDiagram
  BUSINESSES ||--o{ SPECIALISTS : has
  SPECIALISTS ||--o{ OFFERINGS : sells
  SERVICES ||--o{ OFFERINGS : defines
  SPECIALISTS ||--o{ SLOTS : owns
  FORMS ||--o{ REQUESTS : versions
  REQUESTS o|--o{ PROPOSALS : quotes
  BOOKINGS o|--o{ PROPOSALS : moves
  SLOTS ||--o| BOOKINGS : occupies
  BOOKINGS ||--o| REVIEWS : permits
  BUSINESSES ||--o{ ORDERS : pays
  ORDERS ||--o{ ATTEMPTS : tracks
  ATTEMPTS ||--o{ RECEIPTS : verifies
  ORDERS ||--o| GRANTS : extends
```

در دیتابیس تازه و یک‌بارمصرف با افزونه btree_gist، متغیرهای PG را به همان محیط آزمون متصل کنید. دستورات زیر را در پوشه data اجرا کنید. آزمون خودش seed را اجرا می‌کند. برای مشاهده داده به تنهایی فقط seed.sql را پس از schema.sql اجرا کنید. فایل seed در تولید اجرا نشود.

```sh
psql -v ON_ERROR_STOP=1 -f schema.sql
python -m pip install 'psycopg[binary]'
python check.py
```

زمان مرجع پیشنهادی داده ۲۰۲۷/۰۱/۰۳ ساعت ۰۸ UTC و شنبه برابر روز صفر است. شناسه ۱ مالک، ۲ مشتری، ۳ مالک دیگر و ۴ مدیر نظارت است. شماره‌ها عمداً شماره قابل ارسال نیستند. کلید تصویر ساختگی است. تحویل بیرونی باید خاموش باشد.

## مرزهای تضمین

قید مرکب، نسبت متخصص و خدمت را کنترل می‌کند. slot مرجع واحد اشغال است و hold منقضی باید زیر قفل آزاد شود. اختیارات کاربر، وضعیت رسانه، پاسخ فرم، ساعت تهران، تطبیق مبلغ رسید با سفارش، حق نظر و تاریخ‌های قرارداد را لایه کاربرد قبل از commit کنترل کند. حساب برنامه مجوز تغییر ساختار یا ویرایش گذشته audit ندارد. جداسازی نقش‌های migration، runtime و backup در استقرار انجام شود.

اولین آزمایش موازی بدون قفل متخصص بن‌بست داشت. قفل FOR UPDATE پیش از نوشتن، در سه اجرای مستقل با هشت اتصال برای یک بازه فقط یک موفقیت داد. این تست ظرفیت نهایی API، هم‌زمانی callback واقعی یا Redis را اندازه نمی‌گیرد.
