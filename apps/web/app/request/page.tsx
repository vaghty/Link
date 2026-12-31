import { Frame } from "@/components/frame";
import { studio, type Search } from "@/lib/server";
import CustomForm from "./custom";
export default async function Page({ searchParams }: Search) {
  const slug = (await searchParams).studio;
  const page = await studio(slug);
  return (
    <Frame title="درخواست اختصاصی" back={"/?studio=" + slug}>
      {!page ? (
        <p>دریافت فرم ممکن نشد.</p>
      ) : page.business.calendarOpen && page.form?.active ? (
        <CustomForm key={slug} page={page} form={page.form} />
      ) : (
        <p>فعلاً درخواست اختصاصی پذیرفته نمی‌شود.</p>
      )}
    </Frame>
  );
}
