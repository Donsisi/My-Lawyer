"use client";

import Link from "next/link";
import { useState } from "react";
import {
  ArrowLeft,
  ArrowRight,
  ShieldCheck,
  Scale,
  Smartphone,
  LockKeyhole,
  CheckCircle2,
} from "lucide-react";

function normalizeDigits(value: string) {
  return value
    .replace(/[۰-۹]/g, (d) => String("۰۱۲۳۴۵۶۷۸۹".indexOf(d)))
    .replace(/[٠-٩]/g, (d) => String("٠١٢٣٤٥٦٧٨٩".indexOf(d)));
}

export default function LoginPage() {
  const [mobile, setMobile] = useState("");
  const [step, setStep] = useState<"mobile" | "otp">("mobile");
  const [otp, setOtp] = useState("");
  const [error, setError] = useState("");

  const cleanMobile = normalizeDigits(mobile).replace(/\D/g, "");
  const validMobile = /^09\d{9}$/.test(cleanMobile);

  function continueToOtp() {
    if (!validMobile) {
      setError("شماره موبایل معتبر ایران را وارد کنید.");
      return;
    }

    setError("");
    setStep("otp");
  }

  function verifyOtp() {
    if (!/^\d{6}$/.test(otp)) {
      setError("کد تأیید باید ۶ رقم باشد.");
      return;
    }

    setError("اتصال به سرویس احراز هویت هنوز پیاده‌سازی نشده است.");
  }

  return (
    <main className="auth-page">
      <header className="auth-header">
        <Link href="/" className="auth-brand">
          <span className="auth-brand-mark">M</span>
          <span>My<span>Lawyer</span></span>
        </Link>
        <Link href="/" className="auth-back">
          بازگشت به صفحه اصلی <ArrowLeft size={16} />
        </Link>
      </header>

      <section className="auth-layout">
        <div className="auth-form-side">
          <div className="auth-form-wrap">
            <div className="auth-mobile-brand">
              <span className="auth-icon"><Scale size={27} /></span>
            </div>

            <span className="auth-kicker">ورود به حساب کاربری</span>

            <h1>
              {step === "mobile"
                ? "خوش آمدید"
                : "تأیید شماره موبایل"}
            </h1>

            <p className="auth-description">
              {step === "mobile"
                ? "برای ادامه و دسترسی به خدمات حقوقی، شماره موبایل خود را وارد کنید."
                : `کد تأیید شش‌رقمی برای شماره ${cleanMobile} را وارد کنید.`}
            </p>

            {step === "mobile" ? (
              <>
                <label className="auth-label" htmlFor="mobile">
                  شماره موبایل
                </label>

                <div className="auth-input-wrap" dir="ltr">
                  <Smartphone size={19} />
                  <span className="country-code">+98</span>
                  <input
                    id="mobile"
                    type="tel"
                    inputMode="numeric"
                    autoComplete="tel-national"
                    placeholder="9123456789"
                    value={mobile}
                    maxLength={14}
                    onChange={(e) => {
                      setMobile(e.target.value);
                      setError("");
                    }}
                  />
                </div>

                <p className="auth-hint">
                  شماره موبایل باید متعلق به خودتان باشد.
                </p>

                <button className="auth-submit" onClick={continueToOtp}>
                  ادامه
                  <ArrowLeft size={18} />
                </button>
              </>
            ) : (
              <>
                <label className="auth-label" htmlFor="otp">
                  کد تأیید
                </label>

                <div className="auth-input-wrap otp-input-wrap" dir="ltr">
                  <LockKeyhole size={19} />
                  <input
                    id="otp"
                    type="text"
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    placeholder="کد ۶ رقمی"
                    value={otp}
                    maxLength={6}
                    onChange={(e) => {
                      setOtp(normalizeDigits(e.target.value).replace(/\D/g, ""));
                      setError("");
                    }}
                  />
                </div>

                <button className="auth-submit" onClick={verifyOtp}>
                  تأیید و ادامه
                  <ArrowLeft size={18} />
                </button>

                <button
                  className="auth-text-button"
                  onClick={() => {
                    setStep("mobile");
                    setOtp("");
                    setError("");
                  }}
                >
                  <ArrowRight size={15} />
                  تغییر شماره موبایل
                </button>
              </>
            )}

            {error && <div className="auth-error">{error}</div>}

            <div className="auth-prototype-note">
              <ShieldCheck size={17} />
              <span>
                نسخه آزمایشی رابط کاربری؛ ارسال و تأیید پیامک هنوز به سرویس
                احراز هویت متصل نشده است.
              </span>
            </div>

            <div className="auth-terms">
              با ورود به سامانه، <Link href="/terms">شرایط استفاده</Link> و
              <Link href="/privacy"> حریم خصوصی</Link> را می‌پذیرید.
            </div>
          </div>
        </div>

        <aside className="auth-visual">
          <div className="auth-visual-content">
            <div className="auth-visual-top">
              <span className="auth-visual-logo">M</span>
              <span>MY LAWYER</span>
            </div>

            <div className="auth-visual-center">
              <div className="auth-shield">
                <Scale size={58} strokeWidth={1.4} />
              </div>
              <h2>مسیر حقوقی روشن‌تر،<br />با انتخاب آگاهانه‌تر.</h2>
              <p>
                دسترسی آسان به خدمات حقوقی و ارتباط با وکلای متخصص،
                در یک تجربه ساده و امن.
              </p>
            </div>

            <div className="auth-benefits">
              <div><CheckCircle2 size={18} /> تجربه ساده و یکپارچه</div>
              <div><CheckCircle2 size={18} /> دسترسی به خدمات حقوقی</div>
              <div><CheckCircle2 size={18} /> حفظ حریم خصوصی کاربران</div>
            </div>
          </div>
          <div className="auth-decoration auth-decoration-one" />
          <div className="auth-decoration auth-decoration-two" />
        </aside>
      </section>

      <footer className="auth-footer">
        <span>© My Lawyer</span>
        <span>پلتفرم خدمات حقوقی</span>
      </footer>
    </main>
  );
}
