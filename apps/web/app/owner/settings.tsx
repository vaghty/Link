"use client";
import { useState, type FormEvent } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import Image from "next/image";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { Recovery } from "@/components/recovery";
import { api, unwrap, intent, type Dto } from "@/lib/api";
import { digits, toman, numberFa } from "@/lib/format";
import { useAction } from "./action";
import { Pin } from "./pin";

type Props = { bid: number; section: string; id: string; source?: string };
type Page = Dto["PublicPage"];
async function upload(
  bid: number,
  kind: Dto["Upload"]["kind"],
  file: File | undefined,
) {
  if (!file?.size) return;
  const target = unwrap(
    await api.POST("/media", {
      params: { header: intent() },
      body: { bid, kind, mime: file.type, bytes: file.size },
    }),
  );
  const result = await fetch(target.put, {
    method: "PUT",
    body: file,
    headers: { "Content-Type": file.type },
  });
  if (!result.ok) throw new Error("upload");
  unwrap(
    await api.POST("/media/{media}/finish", {
      params: { path: { media: target.media }, header: intent() },
    }),
  );
  return target.media;
}
function Picture({ name }: { name: string }) {
  const [src, setSrc] = useState("");
  return (
    <>
      <label>
        {name}
        <input
          type="file"
          accept="image/jpeg,image/png"
          name="file"
          onChange={(e) => {
            const file = e.target.files?.[0];
            if (!file) return;
            const reader = new FileReader();
            reader.onload = () => setSrc(String(reader.result));
            reader.readAsDataURL(file);
          }}
        />
      </label>
      <small>تصویر PNG یا JPEG تا ۵ مگابایت</small>
      {src && (
        <Image
          width={400}
          height={400}
          unoptimized
          className="rounded-xl aspect-square object-cover"
          alt="پیش‌نمایش"
          src={src}
        />
      )}
    </>
  );
}
export function Settings(props: Props) {
  const { section, bid, id } = props;
  const page = useQuery({
    queryKey: ["owner", bid, "preview"],
    queryFn: async () =>
      unwrap(
        await api.GET("/owner/{bid}/preview", { params: { path: { bid } } }),
      ),
    gcTime: 0,
  });
  const posts = useQuery({
    queryKey: ["owner", bid, "posts"],
    enabled: ["page", "posts"].includes(section),
    queryFn: async () =>
      unwrap(
        await api.GET("/owner/{bid}/posts", { params: { path: { bid } } }),
      ),
    gcTime: 0,
  });
  const services = useQuery({
    queryKey: ["owner", bid, "services"],
    enabled: ["page", "services"].includes(section),
    queryFn: async () =>
      unwrap(
        await api.GET("/owner/{bid}/services", { params: { path: { bid } } }),
      ),
    gcTime: 0,
  });
  if (!page.data || page.error)
    return <Recovery error={page.error} retry={page.refetch} />;
  if (section === "profile")
    return <Profile page={page.data} source={props.source} />;
  if (section === "services" && !services.data)
    return <Recovery error={services.error} retry={services.refetch} />;
  if (section === "posts" && !posts.data)
    return <Recovery error={posts.error} retry={posts.refetch} />;
  if (section === "services" || section === "posts") {
    const post = posts.data?.find((x) => x.post === Number(id)),
      service = services.data?.find((x) => x.service === Number(id));
    if (!post && !service && id !== "new") return <p>موردی پیدا نشد.</p>;
    return <Editor {...props} post={post} service={service} />;
  }
  return (
    <Checklist
      page={page.data}
      posts={posts.data}
      services={services.data}
      error={services.error || posts.error}
    />
  );
}
const states: Record<string, string> = {
  draft: "پیش‌نویس خصوصی",
  active: "فعال",
  expired: "پایان اشتراک",
  grace: "مهلت تمدید",
  suspended: "تعلیق شده",
};
function Checklist({
  page,
  posts,
  services,
  error,
}: {
  page: Page;
  posts?: Dto["Post"][];
  services?: Dto["Service"][];
  error: unknown;
}) {
  const { business: b, profile: p } = page;
  const { bid } = b;
  const { run, pending, feedback } = useAction();
  const [copy, setCopy] = useState("");
  const hours = useQuery({
    queryKey: ["owner", bid, "hours"],
    queryFn: async () =>
      unwrap(
        await api.GET("/owner/{bid}/schedule", { params: { path: { bid } } }),
      ),
  });
  const link = (path: string) => "/owner/" + path + "?bid=" + bid;
  const publicNow = ["active", "grace"].includes(b.status);
  const url = "https://" + b.slug + ".vaghty.com";
  function publish(open: boolean) {
    const body = { published: true, calendarOpen: open, version: b.version };
    return run(body, async (header) => {
      unwrap(
        await api.PUT("/owner/{bid}/publication", {
          params: {
            header: { ...header, "If-Match": String(b.version) },
            path: { bid },
          },
          body,
        }),
      );
    });
  }
  return (
    <>
      <section>
        <h2>{b.name}</h2>
        <p>
          {states[b.status]}
          {publicNow && !b.calendarOpen ? " · تقویم بسته" : ""}
        </p>
        <bdi dir="ltr">{b.slug}.vaghty.com</bdi>
      </section>
      <Link className="row justify-between" href={link("profile")}>
        نشانی و پین{" "}
        <small>{p.address && p.lat != null ? "ثبت شده" : "تکمیل نشانی"}</small>
      </Link>
      <Link className="row justify-between" href={link("hours")}>
        ساعت کاری{" "}
        <small>
          {hours.data?.weekly.some((d) => d.windows.length)
            ? "ثبت شده"
            : "تنظیم ساعت"}
        </small>
      </Link>
      <Link className="row justify-between" href={link("form")}>
        فرم درخواست اختصاصی{" "}
        <small>{page.form?.active ? "فعال" : "ایجاد یا ویرایش"}</small>
      </Link>
      <h2>خدمات</h2>
      {services?.map((s) => (
        <Link
          className="row justify-between"
          key={s.service}
          href={link("services/" + s.service)}
        >
          {s.title}
          <small>{s.active ? toman(s.rial) : "غیرفعال"}</small>
        </Link>
      ))}
      <Link href={link("services/new")}>افزودن خدمت</Link>
      <h2>نمونه‌کارها</h2>
      {posts?.map((item) => (
        <Link
          key={item.post}
          className="row justify-between"
          href={link("posts/" + item.post)}
        >
          {item.caption || "پست " + numberFa(item.post)}
          <small>{item.visible ? "قابل نمایش" : "پنهان"}</small>
        </Link>
      ))}
      <Link href={link("posts/new")}>افزودن پست</Link>
      {(!!hours.error || !!error) && (
        <Recovery
          error={error || hours.error}
          retry={() => location.reload()}
        />
      )}
      <details>
        <summary className="cursor-pointer py-3">پیش‌نمایش خصوصی</summary>
        <h2>{b.name}</h2>
        <p>{p.bio}</p>
        <p>{p.address}</p>
        {page.services.map((s) => (
          <p key={s.service}>
            {s.title} · {numberFa(s.minutes)} دقیقه · {toman(s.rial)}
          </p>
        ))}
        {page.form && <p>درخواست اختصاصی</p>}
      </details>
      <Link className="btn" href={link("subscription")}>
        اشتراک و تمدید
      </Link>
      {publicNow && (
        <>
          <Link href={"/?studio=" + b.slug}>باز کردن صفحه</Link>
          <Button
            variant="outline"
            onClick={() =>
              navigator.clipboard.writeText(url).then(
                () => setCopy("لینک کپی شد."),
                () => setCopy(url),
              )
            }
          >
            کپی لینک
          </Button>
          <bdi>{copy}</bdi>
        </>
      )}
      {feedback}
      <Button
        busy={pending}
        onClick={() => publish(!publicNow || !b.calendarOpen)}
      >
        {publicNow
          ? b.calendarOpen
            ? "بستن تقویم"
            : "باز کردن تقویم"
          : "تکمیل و انتشار"}
      </Button>
    </>
  );
}
function Profile({ page, source }: { page: Page; source?: string }) {
  const { run, pending, feedback } = useAction();
  const p = page.profile,
    bid = page.business.bid;
  const [point, setPoint] = useState({
    lat: String(p.lat ?? ""),
    lon: String(p.lon ?? ""),
  });
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const data = new FormData(e.currentTarget);
    const body = {
      version: p.version,
      address: String(data.get("address")).trim() || undefined,
      bio: String(data.get("bio")).trim() || undefined,
      ...(point.lat && point.lon
        ? { lat: Number(point.lat), lon: Number(point.lon) }
        : {}),
    };
    const file = data.get("file") as File;
    await run([body, file.name, file.lastModified], async (header) => {
      const avatar = await upload(bid, "avatar", file);
      unwrap(
        await api.PUT("/owner/{bid}/profile", {
          params: {
            path: { bid },
            header: { ...header, "If-Match": String(p.version) },
          },
          body: { ...body, avatar },
        }),
      );
    });
  }
  return (
    <form onSubmit={submit}>
      <Picture name="تصویر پروفایل" />
      <label>
        معرفی
        <textarea defaultValue={p.bio} name="bio" />
      </label>
      <label>
        نشانی
        <input defaultValue={p.address} name="address" />
      </label>
      <Pin point={point} setPoint={setPoint} source={source} />
      <p>نشانی و موقعیت پس از انتشار عمومی می‌شوند.</p>
      {feedback}
      <Button type="submit" busy={pending}>
        ذخیره تغییرات
      </Button>
    </form>
  );
}
function Editor({
  bid,
  post,
  service,
  section,
}: Props & { post?: Dto["Post"]; service?: Dto["Service"] }) {
  const isPost = section === "posts";
  const router = useRouter();
  const back = "/owner/page?bid=" + bid;
  const { run, feedback, pending } = useAction();
  const [error, fail] = useState("");
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    fail("");
    const form = new FormData(e.currentTarget);
    const value = (name: string) => String(form.get(name) ?? "").trim();
    const active = form.has("active");
    const file = form.get("file") as File;
    if (isPost && !post && !file.size) {
      fail("یک تصویر انتخاب کن.");
      return;
    }
    const amount = digits(value("price")).replace(/[٬,]/g, "");
    if (!isPost && !/^[1-9]\d{0,13}$/.test(amount)) {
      fail("مبلغ صحیح را به تومان وارد کن.");
      return;
    }
    await run(
      [Object.fromEntries(form), file.name, file.lastModified],
      async (header) => {
        const image = await upload(bid, isPost ? "post" : "service", file);
        if (isPost) {
          const body = {
            image: image || post?.image || "",
            visible: active,
            caption: value("caption") || undefined,
          };
          if (post)
            unwrap(
              await api.PUT("/owner/{bid}/posts/{post}", {
                params: {
                  path: { bid, post: post.post },
                  header: { ...header, "If-Match": String(post.version) },
                },
                body,
              }),
            );
          else
            unwrap(
              await api.POST("/owner/{bid}/posts", {
                params: { path: { bid }, header },
                body,
              }),
            );
        } else {
          const body = {
            title: value("title"),
            description: value("description") || undefined,
            minutes: Number(digits(value("minutes"))),
            rial: Number(amount) * 10,
            active,
            image: image || service?.image,
          };
          if (service)
            unwrap(
              await api.PUT("/owner/{bid}/services/{service}", {
                params: {
                  path: { bid, service: service.service },
                  header: { ...header, "If-Match": String(service.version) },
                },
                body,
              }),
            );
          else
            unwrap(
              await api.POST("/owner/{bid}/services", {
                params: { path: { bid }, header },
                body,
              }),
            );
        }
        router.replace(back);
      },
    );
  }
  return (
    <form onSubmit={submit}>
      <Picture name={isPost ? "عکس پست" : "تصویر خدمت"} />
      {isPost ? (
        <label>
          کپشن
          <textarea name="caption" defaultValue={post?.caption} />
        </label>
      ) : (
        <>
          <label>
            نام خدمت
            <input required name="title" defaultValue={service?.title} />
          </label>
          <label>
            توضیح کوتاه
            <input name="description" defaultValue={service?.description} />
          </label>
          <label>
            مدت به دقیقه
            <input
              required
              inputMode="numeric"
              name="minutes"
              defaultValue={service?.minutes}
            />
          </label>
          <label>
            قیمت به تومان
            <input
              required
              inputMode="numeric"
              name="price"
              defaultValue={service && numberFa(service.rial / 10)}
            />
          </label>
        </>
      )}
      <label className="row">
        <input
          type="checkbox"
          name="active"
          defaultChecked={post?.visible ?? service?.active ?? true}
        />
        {isPost ? "نمایش عمومی" : "خدمت فعال است"}
      </label>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      {feedback}
      <Button type="submit" busy={pending}>
        {isPost && !post ? "انتشار" : "ذخیره تغییرات"}
      </Button>
      {post && (
        <Button
          variant="destructive"
          disabled={pending}
          onClick={() => {
            if (confirm("این پست حذف شود؟"))
              void run("delete", async (header) => {
                unwrap(
                  await api.DELETE("/owner/{bid}/posts/{post}", {
                    params: { path: { bid, post: post.post }, header },
                  }),
                );
                router.replace(back);
              });
          }}
        >
          حذف پست
        </Button>
      )}
    </form>
  );
}
