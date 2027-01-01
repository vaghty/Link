import { connection } from "next/server";
import Inbox from "./inbox";

export default async function Notifications() {
  await connection();
  const config = {
    apiKey: process.env.FCM_WEB_API_KEY || "",
    appId: process.env.FCM_WEB_APP_ID || "",
    projectId: process.env.FCM_WEB_PROJECT_ID || "",
    messagingSenderId: process.env.FCM_WEB_SENDER_ID || "",
    vapidKey: process.env.FCM_WEB_VAPID_KEY || "",
  };
  return (
    <Inbox
      config={
        process.env.LINK_MODE === "real" && Object.values(config).every(Boolean)
          ? config
          : undefined
      }
    />
  );
}
