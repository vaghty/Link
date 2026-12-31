import type { Search } from "@/lib/server";
import { Frame } from "@/components/frame";
import SignIn from "./sign-in";
export default async function Page({ searchParams }: Search) {
  const { next } = await searchParams;
  return (
    <Frame title="تأیید شماره" back={next === "booking" ? "/time" : "/"}>
      <SignIn next={next} />
    </Frame>
  );
}
