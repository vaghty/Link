# وقتی لینک · Vaghty Link

**وقتی، لینک نوبت‌دهی کسب‌وکار شما**

نسخهٔ توسعه شامل وب، API، پردازشگر و دادهٔ آزمایشی است. برای اجرا [راهنمای Docker و وب محلی](docs/ops/local-docker.md) و برای ارزیابی [گزارش اجرای محلی](docs/execution/local-run.md) را ببینید. اتصال درگاه واقعی و عرضه هنوز تأیید نشده‌اند.

![چهار نمای معرفی، پروفایل، انتخاب خدمت و مکان](docs/design/landing.png)

## از کجا شروع کنیم؟

| موضوع | سند و خروجی |
|---|---|
| بنیان‌گذار و محصول | [پیشنهاد کسب‌وکار](docs/proposal.fa.md) · [PRD فارسی و ۲۷ سناریو](docs/PRD.fa.md) |
| طراحی | [لندینگ](docs/design/landing.md) · [زبان طراحی، سه‌بعدی و حرکت](docs/design/system.md) · [۳۲ صفحه و حالت](docs/design/pages.md) |
| نمونه قابل مرور | [اطلس HTML](docs/design/atlas.html) · [داده صفحات](docs/design/pages.json) · [پرامپت اولیه](docs/design/prompts.json) · [بازطراحی](docs/design/revisions.json) |
| وب و PWA | [معماری فرانت](docs/frontend.md) · [پیاده‌سازی مدیریت](docs/admin.md) |
| بک‌اند | [معماری سیستم](docs/architecture.md) · [مشخصات اجرایی و تراکنش‌ها](docs/technical.md) |
| API | [راهنما و کاربرد](docs/contracts/README.md) · [فهرست ۷۳ عملیات](docs/contracts/index.md) · [OpenAPI و ۵۲ مدل](docs/contracts/openapi.yaml) · [Mock](docs/contracts/mocks.json) |
| داده | [مدل و آزمون](docs/data/README.md) · [SQL](docs/data/schema.sql) · [Seed](docs/data/seed.sql) · [سناریوها](docs/data/scenarios.json) |
| عملیات | [استقرار و بازگشت](docs/ops/deployment.md) · [امنیت و بازیابی](docs/ops/security.md) · [کارایی، پایش و تحلیل](docs/ops/measurement.md) |
| اجرا | [نقشه راه](docs/roadmap.md) · [قواعد مشترک](AGENTS.md) · [کیفیت](docs/quality.md) · [۴۸ ردیف شواهد](docs/evidence.csv) |

## مرور طرح‌ها

برای اجرای آفلاین، پوشه docs/design را با تصاویرش نگه دارید و atlas.html را در مرورگر باز کنید. منوی بالای اطلس، انتخاب مستقیم هر صفحه و دکمه‌های زیر شرح، حرکت بین مسیرها را فراهم می‌کنند. این نمایشگر برای نقد طرح است و به حساب، پیامک یا درگاه وصل نیست.

| مسیر | مرجع تصویری |
|---|---|
| مشتری | [معرفی، صفحه، خدمت و نشانی](docs/design/landing.png) · [ساعت، هویت، مرور و رسید](docs/design/booking.png) · [سفارش و پیگیری](docs/design/client.png) |
| مالک | [ساخت صفحه و محتوا](docs/design/studio.png) · [امروز و صندوق](docs/design/workday.png) · [خدمات، ساعت و اشتراک](docs/design/manage.png) |
| مدیریت | [چهار نمای ادمین](docs/design/admin.png) |
| حالت‌های تصمیم | [تغییر، لغو، نظر و رسید اشتراک](docs/design/actions.png) |

## بازتولید بررسی‌ها

```sh
cd docs
python -m pip install pyyaml jsonschema openapi-spec-validator
python check_docs.py
```

برای اجرای آزمایش قیدها به [راهنمای دیتابیس](docs/data/README.md) مراجعه کنید. امتیاز محصول به شواهد اجرای واقعی وابسته است. رد شدن هر شرط حیاتی، عرضه را متوقف می‌کند.
