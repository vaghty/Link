import { Frame } from "@/components/frame";
import { studio, type Search } from "@/lib/server";
import Map from "./map";
export default async function Page({ searchParams }: Search) {
  const slug = (await searchParams).studio;
  const page = await studio(slug);
  return (
    <Frame title="نشانی" back={"/?studio=" + slug}>
      {page ? (
        <Map profile={page.profile} source={process.env.SATELLITE_SOURCE} />
      ) : (
        <p>دریافت نشانی ممکن نشد.</p>
      )}
    </Frame>
  );
}
