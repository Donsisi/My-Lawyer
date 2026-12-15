const services = [
  { icon: "⚖", title: "مشاوره حقوقی", desc: "پاسخ تخصصی به پرسش‌های حقوقی" },
  { icon: "📄", title: "تنظیم قرارداد", desc: "تنظیم و بررسی انواع قراردادها" },
  { icon: "🏛", title: "دعاوی حقوقی", desc: "پیگیری پرونده‌های حقوقی و قضایی" },
  { icon: "👨‍👩‍👧", title: "حقوق خانواده", desc: "طلاق، مهریه، حضانت و نفقه" },
  { icon: "🏢", title: "امور ملکی", desc: "خرید، فروش، اجاره و اختلافات ملکی" },
  { icon: "💼", title: "حقوق کسب‌وکار", desc: "امور شرکت‌ها و مسائل تجاری" },
];

const steps = [
  { number: "۰۱", title: "موضوع خود را انتخاب کنید", desc: "نوع نیاز حقوقی خود را مشخص کنید." },
  { number: "۰۲", title: "وکیل مناسب را پیدا کنید", desc: "تخصص و سوابق وکلا را بررسی کنید." },
  { number: "۰۳", title: "ارتباط برقرار کنید", desc: "درخواست خود را ثبت و ارتباط را آغاز کنید." },
];

export default function Home() {
  return (
    <main>
      <header className="header">
        <div className="container nav">
          <a className="brand" href="#">
            <span className="brand-mark">M</span>
            <span>My<span className="brand-light">Lawyer</span></span>
          </a>

          <nav className="nav-links">
            <a href="#services">خدمات حقوقی</a>
            <a href="#lawyers">جست‌وجوی وکیل</a>
            <a href="#how">راهنمای استفاده</a>
            <a href="#about">درباره ما</a>
          </nav>

          <div className="nav-actions">
            <a className="login-link" href="/login">ورود</a>
            <a className="button button-small" href="/signup">ثبت‌نام</a>
          </div>
        </div>
      </header>

      <section className="hero">
        <div className="hero-glow glow-one" />
        <div className="hero-glow glow-two" />
        <div className="container hero-grid">
          <div className="hero-content">
            <div className="eyebrow"><span className="eyebrow-dot" /> همراه مطمئن شما در مسیر حقوقی</div>
            <h1>
              برای مسائل حقوقی،
              <br />
              <span>تنها نمانید.</span>
            </h1>
            <p className="hero-description">
              به وکلای متخصص دسترسی پیدا کنید، خدمات حقوقی موردنیازتان را
              بشناسید و با اطمینان بیشتری برای مسائل قانونی تصمیم بگیرید.
            </p>

            <div className="hero-actions">
              <a className="button" href="#lawyers">پیدا کردن وکیل <span>←</span></a>
              <a className="button button-outline" href="#services">مشاهده خدمات</a>
            </div>

            <div className="hero-note">
              <span className="note-check">✓</span>
              دسترسی ساده‌تر به خدمات حقوقی و تخصص وکلا
            </div>
          </div>

          <div className="hero-visual">
            <div className="visual-orbit orbit-one" />
            <div className="visual-orbit orbit-two" />
            <div className="legal-card">
              <div className="legal-card-top">
                <span className="card-icon">⚖</span>
                <span className="online-label"><i /> سامانه خدمات حقوقی</span>
              </div>
              <div className="legal-emblem">M</div>
              <h3>مسیر حقوقی شما، روشن‌تر</h3>
              <p>انتخاب آگاهانه، ارتباط آسان، خدمات تخصصی</p>
              <div className="card-divider" />
              <div className="card-bottom">
                <span>My Lawyer</span>
                <span className="card-arrow">↙</span>
              </div>
            </div>
            <div className="floating-chip chip-top">
              <span>✓</span>
              انتخاب آگاهانه وکیل
            </div>
            <div className="floating-chip chip-bottom">
              <span>✦</span>
              خدمات حقوقی در دسترس
            </div>
          </div>
        </div>
      </section>

      <section className="trust-strip">
        <div className="container trust-inner">
          <div><strong>شفافیت</strong><span>اطلاعات روشن برای انتخاب بهتر</span></div>
          <div><strong>تخصص</strong><span>دسترسی به حوزه‌های مختلف حقوقی</span></div>
          <div><strong>سادگی</strong><span>تجربه‌ای آسان برای دریافت خدمات</span></div>
        </div>
      </section>

      <section className="section services-section" id="services">
        <div className="container">
          <div className="section-heading">
            <div>
              <span className="section-kicker">خدمات حقوقی</span>
              <h2>برای هر مسئله، <span>یک مسیر روشن</span></h2>
              <p>خدمات حقوقی موردنیاز خود را از میان دسته‌بندی‌های زیر پیدا کنید.</p>
            </div>
            <a className="text-link" href="/services">مشاهده همه خدمات ←</a>
          </div>

          <div className="services-grid">
            {services.map((service) => (
              <a className="service-card" href="/services" key={service.title}>
                <span className="service-icon">{service.icon}</span>
                <h3>{service.title}</h3>
                <p>{service.desc}</p>
                <span className="service-arrow">←</span>
              </a>
            ))}
          </div>
        </div>
      </section>

      <section className="lawyer-section" id="lawyers">
        <div className="container lawyer-grid">
          <div>
            <span className="section-kicker">جست‌وجوی وکیل</span>
            <h2>وکیل مناسب خود را<br /><span>هوشمندانه انتخاب کنید.</span></h2>
            <p>با بررسی حوزه تخصص، سوابق حرفه‌ای و اطلاعات وکلا، انتخاب دقیق‌تری داشته باشید.</p>
          </div>
          <div className="search-panel">
            <label htmlFor="legal-search">به دنبال چه خدماتی هستید؟</label>
            <div className="search-box">
              <span>⌕</span>
              <input id="legal-search" type="search" placeholder="مثلاً وکیل ملکی، مشاوره خانواده..." />
              <a href="/lawyers">جست‌وجو</a>
            </div>
            <div className="popular-searches">
              <span>جست‌وجوهای پرکاربرد:</span>
              <a href="/lawyers">وکیل ملکی</a>
              <a href="/lawyers">وکیل خانواده</a>
              <a href="/lawyers">تنظیم قرارداد</a>
            </div>
          </div>
        </div>
      </section>

      <section className="section how-section" id="how">
        <div className="container">
          <div className="section-heading centered">
            <span className="section-kicker">شروع آسان</span>
            <h2>در سه قدم، به خدمات حقوقی نزدیک‌تر شوید</h2>
            <p>فرآیندی ساده برای پیدا کردن مسیر مناسب حقوقی شما.</p>
          </div>
          <div className="steps-grid">
            {steps.map((step) => (
              <div className="step-card" key={step.number}>
                <span className="step-number">{step.number}</span>
                <h3>{step.title}</h3>
                <p>{step.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      <section className="cta-section" id="about">
        <div className="container cta-inner">
          <div>
            <span className="cta-kicker">My Lawyer</span>
            <h2>آگاهانه‌تر تصمیم بگیرید.</h2>
            <p>مسیر دسترسی به خدمات حقوقی را ساده‌تر آغاز کنید.</p>
          </div>
          <a className="button button-white" href="/signup">شروع کنید <span>←</span></a>
        </div>
      </section>

      <footer className="footer">
        <div className="container footer-inner">
          <a className="brand footer-brand" href="#">
            <span className="brand-mark">M</span>
            <span>My<span className="brand-light">Lawyer</span></span>
          </a>
          <p>پلتفرمی برای دسترسی آسان‌تر به خدمات حقوقی</p>
          <span className="copyright">© تمامی حقوق محفوظ است.</span>
        </div>
      </footer>
    </main>
  );
}
