"""Pin the pre-test acceptance matrix and verify live counts from repo root."""
import csv, json, re, yaml
from pathlib import Path

docs = Path("docs")
api = yaml.safe_load((docs / "contracts/openapi.yaml").read_text())
rows = list(csv.DictReader((docs / "evidence.csv").open()))
pages = json.loads((docs / "design/pages.json").read_text())
cases = re.findall(r"^\| (T\d+).*", (docs / "PRD.fa.md").read_text(), re.M)
counts = (
    len(re.findall(r"^\| [۰-۹]+ ", (docs / "roadmap.md").read_text(), re.M)),
    len(pages), sum(map(len, api["paths"].values())), len(api["components"]["schemas"]),
    (docs / "data/schema.sql").read_text().count("CREATE TABLE "), len(set(cases)), len(rows)
)
print("phases, views, operations, models, reference tables, scenarios, evidence", counts)
assert counts == (14,32,75,53,28,27,48)
with (docs / "execution/weights.csv").open("w") as f:
    writer = csv.writer(f, lineterminator="\n")
    writer.writerow(["scope","correctness30","recovery20","ux15","privacy15","performance10","operations10"])
    for i,row in enumerate(rows):
        check = row["check"]
        writer.writerow([row["scope"], pages[i]["cta"] if i < 32 else check,
            check if i < 32 else "قطع وابستگی و تکرار بدون اثر مضاعف",
            "RTL 320، صفحه کلید، لمس 44 و بزرگنمایی" if i < 32 else "خطای فارسی قابل پیگیری و راهنمای بازیابی",
            "دسترسی غیرمجاز و عدم نشت در لاگ و کش",
            "بودجه موبایل طبق measurement.md" if i < 32 else "بار پله‌ای و نسبت خطا طبق measurement.md",
            "اجرای مجدد از checkout پاک و trace بدون داده شخصی"])
