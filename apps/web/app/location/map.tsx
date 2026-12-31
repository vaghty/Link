"use client";
import { useEffect, useRef, useState } from "react";
import { MapPin } from "lucide-react";
import type { Dto } from "@/lib/api";
import { Button } from "@ui/button";
import "maplibre-gl/dist/maplibre-gl.css";
export default function LocationMap({
  profile,
  source,
}: {
  profile: Dto["Profile"];
  source?: string;
}) {
  const { address, lat, lon } = profile;
  const area = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  const [feedback, setFeedback] = useState("");
  const coordinates =
    lat !== undefined && lon !== undefined ? lat + ", " + lon : "";
  useEffect(() => {
    const container = area.current;
    if (lat === undefined || lon === undefined || !source || !container) return;
    let disposed = false,
      clear: (() => void) | undefined;
    import("maplibre-gl")
      .then(({ Map, Marker }) => {
        if (disposed) return;
        const map = new Map({
          container,
          center: [lon, lat],
          zoom: 17,
          style: {
            version: 8,
            sources: {
              satellite: { type: "raster", tiles: [source], tileSize: 256 },
            },
            layers: [{ id: "satellite", type: "raster", source: "satellite" }],
          },
        });
        clear = () => map.remove();
        map.on("error", () => setFailed(true));
        new Marker({ color: "#2046ed" }).setLngLat([lon, lat]).addTo(map);
      })
      .catch(() => setFailed(true));
    return () => {
      disposed = true;
      clear?.();
    };
  }, [lat, lon, source]);
  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value);
      setFeedback("کپی شد.");
    } catch {
      setFeedback("متن را انتخاب و کپی کن.");
    }
  }
  return (
    <>
      {source && coordinates && !failed ? (
        <div ref={area} className="min-h-72 flex-1" />
      ) : (
        <div className="rounded-2xl bg-slate-950 text-white min-h-52 grid place-content-center gap-4">
          <MapPin className="mx-auto" size={48} />
          تصویر نقشه در دسترس نیست
        </div>
      )}
      {address && <h2>{address}</h2>}
      {coordinates && (
        <>
          <bdi dir="ltr" className="text-center">
            {coordinates}
          </bdi>
          <Button variant="outline" onClick={() => copy(coordinates)}>
            کپی مختصات
          </Button>
        </>
      )}
      {address && <Button onClick={() => copy(address)}>کپی نشانی</Button>}
      <p role="status">{feedback}</p>
    </>
  );
}
