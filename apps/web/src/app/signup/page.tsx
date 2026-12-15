import Link from "next/link";
import { ArrowRight, UserRound, Scale, ShieldCheck } from "lucide-react";

const roles = [
  {
    title: "موکل هستم",
    description: "برای دریافت خدمات حقوقی و ارتباط با وکیل",
    icon: UserRound,
  },
  {
    title: "وکیل هستم",
    description: "برای معرفی تخصص و ارائه خدمات حقوقی",
    icon: Scale,
  },
];

export default function SignupPage() {
  return (
    <main className="auth-page">
      <header className="auth-header">
        <Link href="/" className="auth-brand">
          <span className="auth-brand-mark">M</span>
          <span>My<span>Lawyer</span></span>
        </Link>
        <Link href="/" className="auth-back">
          بازگشت به صفحه اصلی <ArrowRight size={16} />
        </Link>
      </header>

      <section className="auth-form-side" style={{ flex: 1 }}>
        <div className="auth-form-wrap">
          <span className="auth-kicker">ایجاد حساب کاربری</span>
          <h1>به My Lawyer بپیوندید</h1>
          <p className="auth-description">
            برای شروع، نوع حساب کاربری خود را انتخاب کنید.
          </p>

          <div style={{ display: "grid", gap: 13 }}>
            {roles.map((role) => {
              const Icon = role.icon;
              return (
                <Link
                  key={role.title}
                  href="/login"
                  style={{
                    display: "flex",
                    alignItems: "center",
                    gap: 15,
                    padding: 20,
                    border: "1px solid #E7EAEE",
                    borderRadius: 12,
                    color: "#172B4D",
                  }}
                >
                  <span className="auth-icon"><Icon size={24} /></span>
                  <span style={{ flex: 1 }}>
                    <strong style={{ display: "block", marginBottom: 5 }}>
                      {role.title}
                    </strong>
                    <small style={{ color: "#7B8492" }}>
                      {role.description}
                    </small>
                  </span>
                  <ArrowRight size={18} />
                </Link>
              );
            })}
          </div>

          <div className="auth-prototype-note">
            <ShieldCheck size={17} />
            ثبت‌نام و اعتبارسنجی حرفه‌ای وکلا در مرحله بعد به سامانه هویت متصل می‌شود.
          </div>

          <div className="auth-terms">
            قبلاً حساب دارید؟ <Link href="/login">وارد شوید</Link>
          </div>
        </div>
      </section>
    </main>
  );
}
