import { studio, type Search } from "@/lib/server";
import { Frame } from "@/components/frame";
import Services from "./services";
export default async function Page({ searchParams }: Search) {
  const { studio: slug } = await searchParams;
  const page = await studio(slug);
  return (
    <Frame title="انتخاب خدمت" back={"/?studio=" + slug}>
      {page ? (
        <Services page={page} key={slug} />
      ) : (
        <p role="alert">دریافت خدمات ممکن نشد.</p>
      )}
    </Frame>
  );
}
