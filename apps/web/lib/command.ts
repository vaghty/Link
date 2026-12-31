"use client";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { intent } from "./api";
import { useRef } from "react";

// Keep the key only in this mounted flow. A retry needs a fresh gesture.
// networkMode always prevents delayed mutation replay when a device reconnects.
export function useCommand<T, U>(
  run: (data: T, key: ReturnType<typeof intent>) => Promise<U>,
  done?: (result: U) => void,
) {
  const cache = useQueryClient();
  const previous = useRef<{
    body: string;
    key: ReturnType<typeof intent>;
  } | null>(null);
  return useMutation({
    networkMode: "always",
    retry: false,
    gcTime: 0,
    mutationFn: (data: T) => {
      const body = JSON.stringify(data);
      if (previous.current?.body !== body)
        previous.current = { body, key: intent() };
      return run(data, previous.current.key);
    },
    onSuccess: async (result) => {
      previous.current = null;
      await cache.invalidateQueries();
      done?.(result);
    },
  });
}
