# فهرست عملیات نسخه یک

| نقش | مسیر | ورودی | خروجی | کاربرد |
|---|---|---|---|---|
| public | `POST /admin/login` | AdminLogin | Ack | ورود مستقل مدیر با رمز و رمزساز |
| admin | `DELETE /admin/session` | - | Ack | خروج از نشست مدیریت |
| public | `POST /otp` | Phone | Challenge | ارسال کد با محدودیت شماره و دستگاه |
| public | `POST /verify` | Code | Actor | تأیید چالش و ایجاد نشست بدون ثبت نوبت |
| user | `DELETE /session` | - | Ack | خروج و قطع پوش همین نشست |
| public | `GET /pages/{slug}` | - | PublicPage | دریافت صفحه منتشرشده و مسیرهای مجاز |
| public | `GET /pages/{slug}/posts` | - | Post[] | فقط پست‌های عمومی |
| public | `GET /pages/{slug}/reviews` | - | PublicReview[] | فقط نظرات قابل نمایش |
| public | `GET /pages/{slug}/slots?service:n,sid:n,day:d` | - | Slot[] | زمان‌های آزاد برای کل مدت خدمت |
| public | `GET /tariffs` | - | Tariff[] | دو تعرفه جاری |
| user | `POST /businesses` | NewBusiness | Business | ساخت پیش‌نویس و متخصص پیش‌فرض |
| owner | `GET /owner/{bid}` | - | Business | مشاهده پیش‌نویس و وضعیت |
| owner | `GET /owner/{bid}/availability?day:d,minutes:n` | - | Slot[] | زمان‌های قابل پیشنهاد مالک برای خدمت اختصاصی |
| party | `GET /bookings/{booking}/availability?day:d` | - | Slot[] | انتخاب زمان جایگزین با مدت همان نوبت |
| owner | `GET /owner/{bid}/preview` | - | PublicPage | پیش‌نمایش خصوصی بدون کش |
| owner | `PUT /owner/{bid}/profile` | Profile | Business | ذخیره اطلاعات و پین |
| owner | `PUT /owner/{bid}/publication` | Publication | Business | بررسی شروط انتشار یا بستن تقویم |
| owner | `GET /owner/{bid}/services` | - | Service[] | فهرست کامل خدمات |
| owner | `POST /owner/{bid}/services` | WriteService | Service | ساخت خدمت و ارائه پیش‌فرض |
| owner | `PUT /owner/{bid}/services/{service}` | WriteService | Service | ویرایش یا غیرفعال‌سازی با حفظ سوابق |
| owner | `GET /owner/{bid}/schedule` | - | Schedule | برنامه محلی و استثناها |
| owner | `PUT /owner/{bid}/schedule` | Schedule | Schedule | اعتبارسنجی بازه‌ها و گزارش تعارض |
| owner | `GET /owner/{bid}/form` | - | Form | نسخه جاری سؤال‌ها |
| owner | `PUT /owner/{bid}/form` | Form | Form | انتشار نسخه جدید فرم با کنترل نسخه فعلی |
| owner | `GET /owner/{bid}/posts` | - | Post[] | مرور پست‌های مخفی و عمومی |
| owner | `POST /owner/{bid}/posts` | PostInput | Post | افزودن عکس عمومی آماده |
| owner | `PUT /owner/{bid}/posts/{post}` | PostInput | Post | تغییر کپشن و نمایش |
| owner | `DELETE /owner/{bid}/posts/{post}` | - | Ack | حذف منطقی و ابطال کش |
| user | `POST /media` | Upload | UploadTarget | اخذ مجوز کوتاه آپلود محدود |
| user | `POST /media/{media}/finish` | - | Ack | کنترل نوع و حجم و آماده‌سازی رسانه |
| user | `GET /media/{media}` | - | Resource | دسترسی مجاز به فایل با لینک موقت |
| customer | `POST /bookings` | Reserve | Booking | ثبت صریح نوبت آماده و بازبینی نسخه |
| customer | `GET /bookings` | - | Booking[] | نوبت‌های من |
| owner | `GET /owner/{bid}/bookings?day:d` | - | Booking[] | برنامه متخصص در روز تهران |
| party | `GET /bookings/{booking}` | - | Booking | جزئیات طرف مجاز |
| party | `POST /bookings/{booking}/cancel` | Cancel | Booking | لغو یک‌طرفه پیش از شروع |
| party | `POST /bookings/{booking}/moves` | Move | Proposal | نگهداری زمان جایگزین با حفظ وقت اصلی |
| owner | `POST /bookings/{booking}/outcome` | Outcome | Booking | ثبت نتیجه پس از پایان |
| customer | `PUT /bookings/{booking}/review` | ReviewInput | Review | یک نظر برای نوبت انجام‌شده |
| customer | `DELETE /bookings/{booking}/review` | - | Ack | حذف نظر خود |
| owner | `PUT /bookings/{booking}/reply` | Reply | Review | پاسخ مالک |
| owner | `POST /bookings/{booking}/report` | Reason | Ack | گزارش بدون حذف امتیاز |
| customer | `POST /requests` | Submission | Request | ثبت صریح درخواست بدون اشغال زمان |
| customer | `GET /requests` | - | Request[] | درخواست‌های من |
| owner | `GET /owner/{bid}/requests` | - | Request[] | صندوق متخصص |
| party | `GET /requests/{request}` | - | Request | پاسخ‌های خصوصی نسخه اصلی |
| owner | `POST /requests/{request}/decline` | Reason | Request | رد با دلیل |
| customer | `POST /requests/{request}/withdraw` | - | Request | انصراف و آزادسازی |
| owner | `POST /requests/{request}/quotes` | Quote | Proposal | صدور یا جایگزینی پیشنهاد با نگهداری زمان |
| party | `GET /proposals/{proposal}` | - | Proposal | خواندن مهلت و شرایط |
| party | `POST /proposals/{proposal}/decision` | Decision | Result | تصمیم طرف مقابل یا پس گرفتن توسط فرستنده |
| owner | `GET /owner/{bid}/subscription` | - | Subscription | دوره، مهلت و سوابق |
| owner | `POST /orders` | NewOrder | Order | ایجاد سفارش نسخه‌دار فقط برای اشتراک |
| owner | `GET /orders/{order}` | - | Order | وضعیت معتبر پس از بازگشت |
| owner | `POST /orders/{order}/check` | - | Order | پیگیری بدون برداشت تازه |
| user | `GET /notifications` | - | Notification[] | اعلان‌های همین حساب |
| user | `POST /notifications/{event}/seen` | - | Ack | خوانده‌شدن |
| user | `PUT /devices/{device}` | Token | Ack | ثبت توکن همین نشست |
| user | `DELETE /devices/{device}` | - | Ack | قطع همین دستگاه |
| admin | `GET /admin/businesses` | - | Business[] | جست‌وجو و بررسی انتشار |
| admin | `PUT /admin/businesses/{bid}` | Moderate | Business | تعلیق یا بازگردانی با ثبت دلیل |
| admin | `PUT /admin/businesses/{bid}/profile` | Profile | Business | اصلاح نشانی و معرفی با ثبت تغییر |
| admin | `GET /admin/services` | - | Service[] | فهرست سراسری خدمات |
| admin | `PUT /admin/businesses/{bid}/services/{service}` | WriteService | Service | اصلاح یا توقف خدمت |
| admin | `GET /admin/businesses/{bid}/form` | - | Form | ساختار فرم بدون پاسخ‌ها |
| admin | `PUT /admin/prices/{term}` | EditPrice | Tariff | ثبت نسخه جدید یک تعرفه |
| admin | `GET /admin/orders` | - | Order[] | بررسی پرداخت‌ها |
| admin | `POST /admin/orders/{order}/check` | Reason | Order | ارجاع به پردازش تطبیق |
| admin | `GET /admin/reports` | - | Review[] | نظرات گزارش‌شده |
| admin | `PUT /admin/reports/{booking}` | Moderate | Review | تعیین نمایش و ثبت علت |
| admin | `GET /admin/rules` | - | Rule[] | مشاهده قواعد |
| admin | `POST /admin/rules` | RuleInput | Rule | ایجاد قاعده نسخه‌دار |
| admin | `PUT /admin/rules/{rule}` | RuleInput | Rule | ویرایش یا توقف قاعده |
| admin | `POST /admin/rules/test` | TestRule | Match | بررسی تطابق پیش از فعال‌سازی |
| admin | `GET /admin/audit` | - | Audit[] | مرور سابقه دسترسی مجاز |
