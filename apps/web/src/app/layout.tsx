import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "My Lawyer | وکیل همراه شما",
  description: "دسترسی آسان و هوشمند به خدمات حقوقی و وکلای متخصص در ایران",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="fa" dir="rtl">
      <body>{children}</body>
    </html>
  );
}
