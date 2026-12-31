"use client";
import { useState, useRef, useEffect } from "react";
import { Button } from "@ui/button";
import { MapPin } from "lucide-react";
import "maplibre-gl/dist/maplibre-gl.css";
type Point = { lat: string; lon: string };
export function Pin({
  source,
  point,
  setPoint,
}: {
  source?: string;
  point: Point;
  setPoint: (p: Point) => void;
}) {
  const area = useRef<HTMLDivElement>(null);
  const [hint, say] = useState("");
  const [open, show] = useState(false);
  const [initial] = useState(point);
  useEffect(() => {
    const container = area.current;
    if (!container || !source || !open) return;
    let stop = false,
      dispose: (() => void) | undefined;
    import("maplibre-gl")
      .then(({ Map }) => {
        if (stop) return;
        const map = new Map({
          container,
          zoom: 16,
          center: [Number(initial.lon || 51.39), Number(initial.lat || 35.7)],
          style: {
            version: 8,
            sources: {
              satellite: { type: "raster", tiles: [source], tileSize: 256 },
            },
            layers: [{ id: "satellite", source: "satellite", type: "raster" }],
          },
        });
        map.on("moveend", () => {
          const center = map.getCenter();
          setPoint({ lat: center.lat.toFixed(6), lon: center.lng.toFixed(6) });
        });
        map.on("error", () =>
          say("تصویر نقشه در دسترس نیست. مختصات را دستی وارد کن."),
        );
        dispose = () => map.remove();
      })
      .catch(() => say("نقشه در دسترس نیست."));
    return () => {
      stop = true;
      dispose?.();
    };
  }, [initial, open, setPoint, source]);
  return (
    <>
      <Button
        variant="outline"
        onClick={() => {
          if (!navigator.geolocation) {
            say("موقعیت را دستی وارد کن.");
            return;
          }
          navigator.geolocation.getCurrentPosition(
            ({ coords }) => {
              show(false);
              setPoint({
                lat: coords.latitude.toFixed(6),
                lon: coords.longitude.toFixed(6),
              });
              say("پیش از ذخیره موقعیت را بررسی کن.");
            },
            () => say("موقعیت دریافت نشد. مختصات را دستی وارد کن."),
          );
        }}
      >
        دریافت موقعیت دستگاه
      </Button>
      {source && (
        <Button variant="outline" onClick={() => show(!open)}>
          {open ? "ثبت موقعیت" : "تعیین روی نقشه"}
        </Button>
      )}
      {open && (
        <div className="relative">
          <div className="h-72" ref={area} />
          <MapPin
            size={40}
            fill="#2046ed"
            color="white"
            className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-full pointer-events-none"
          />
        </div>
      )}
      <p role="status">
        {hint ||
          (!source ? "تصویر نقشه در دسترس نیست. مختصات را بررسی کن." : "")}
      </p>
      <div className="grid grid-cols-2 gap-3">
        {(["lat", "lon"] as const).map((k) => (
          <label key={k}>
            {k === "lat" ? "عرض جغرافیایی" : "طول جغرافیایی"}
            <input
              type="number"
              step="any"
              dir="ltr"
              min={k === "lat" ? -90 : -180}
              max={k === "lat" ? 90 : 180}
              value={point[k]}
              required={!!(point.lat || point.lon)}
              onChange={(e) => setPoint({ ...point, [k]: e.target.value })}
            />
          </label>
        ))}
      </div>
    </>
  );
}
