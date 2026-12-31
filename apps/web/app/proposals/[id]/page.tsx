"use client";
import { useParams, useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { Frame, Summary } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Button } from "@ui/button";
import { api, unwrap, message, type Dto } from "@/lib/api";
import { dateFa, timeFa, numberFa } from "@/lib/format";
import { useCommand } from "@/lib/command";
const states = {
  open: "در انتظار پاسخ",
  accepted: "پذیرفته شده",
  expired: "منقضی شده",
  withdrawn: "پس گرفته شده",
  rejected: "رد شده",
  replaced: "جایگزین شده",
};
export default function Proposal() {
  const proposal = Number(useParams<{ id: string }>().id);
  const router = useRouter();
  const q = useQuery({
    queryKey: ["proposal", proposal],
    queryFn: async () =>
      unwrap(
        await api.GET("/proposals/{proposal}", {
          params: { path: { proposal } },
        }),
      ),
    gcTime: 0,
    refetchInterval: (data) =>
      data.state.data?.state === "open" ? 30000 : false,
  });
  const p = q.data;
  const old = useQuery({
    queryKey: ["booking", p?.booking],
    enabled: !!p?.booking,
    queryFn: async () =>
      unwrap(
        await api.GET("/bookings/{booking}", {
          params: { path: { booking: p!.booking! } },
        }),
      ),
    gcTime: 0,
  });
  const decide = useCommand(
    async (action: Dto["Decision"]["action"], header) =>
      unwrap(
        await api.POST("/proposals/{proposal}/decision", {
          params: { path: { proposal }, header },
          body: { action },
        }),
      ),
    (result) => {
      if (result.booking)
        router.replace("/appointments/" + result.booking.booking);
    },
  );
  if (!p || q.error)
    return (
      <Frame title="پیشنهاد" back="/me">
        <Recovery error={q.error} retry={q.refetch} />
      </Frame>
    );
  const minutes = (Date.parse(p.end) - Date.parse(p.start)) / 60000;
  return (
    <Frame title={p.booking ? "پیشنهاد تغییر زمان" : "پیشنهاد"} back="/me">
      {p.booking && (
        <>
          <h2>وقت فعلی</h2>
          {old.data ? (
            <Summary {...old.data} />
          ) : (
            <Recovery error={old.error} retry={old.refetch} />
          )}
          <h2>وقت پیشنهادی</h2>
        </>
      )}
      <Summary {...p} />
      <p>{numberFa(minutes)} دقیقه</p>
      <p className="note">
        {states[p.state]} · مهلت پاسخ {dateFa(p.deadline)} ساعت{" "}
        <bdi>{timeFa(p.deadline)}</bdi>
      </p>
      {decide.error && (
        <p className="error" role="alert">
          {message(decide.error)}
        </p>
      )}
      {p.state === "open" &&
        (!p.booking || !!old.data) &&
        !decide.isSuccess &&
        (p.mine ? (
          <Button
            variant="outline"
            busy={decide.isPending}
            onClick={() => decide.mutate("withdraw")}
          >
            پس گرفتن پیشنهاد
          </Button>
        ) : (
          <>
            <Button
              busy={decide.isPending}
              onClick={() => decide.mutate("accept")}
            >
              {p.booking ? "پذیرش تغییر زمان" : "تأیید و ثبت نوبت"}
            </Button>
            <Button
              variant="outline"
              busy={decide.isPending}
              onClick={() => decide.mutate("reject")}
            >
              رد پیشنهاد
            </Button>
          </>
        ))}
    </Frame>
  );
}
