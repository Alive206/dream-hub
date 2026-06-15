import { FormEvent, useState } from "react";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [remember, setRemember] = useState(false);

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
  }

  return (
    <div className="login-page">
      <div className="dream-overlay" />

      <div className="login-card">
        <div className="brand">
          <img className="brand-full-logo" src="/images/logo.png" alt="DreamHub logo" />
        </div>

        <form className="login-form" onSubmit={handleSubmit}>
          <div className="field-group">
            <label htmlFor="email">Email Address</label>
            <div className="input-wrap">
              <span className="input-icon">✉</span>
              <input
                id="email"
                type="email"
                placeholder="Enter your email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                required
              />
            </div>
          </div>

          <div className="field-group">
            <label htmlFor="password">Password</label>
            <div className="input-wrap">
              <span className="input-icon">🔒</span>
              <input
                id="password"
                type="password"
                placeholder="Enter your password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
              />
              <span className="input-icon trailing">◌</span>
            </div>
          </div>

          <div className="form-row">
            <label className="checkbox">
              <input
                type="checkbox"
                checked={remember}
                onChange={(event) => setRemember(event.target.checked)}
              />
              <span>Remember me</span>
            </label>
            <button className="link-btn" type="button">
              Forgot password?
            </button>
          </div>

          <button className="primary-btn" type="submit">
            Sign In ✦
          </button>

          <div className="divider">
            <span>or</span>
          </div>

          <button className="secondary-btn" type="button">
            Create Account
          </button>
        </form>

        <p className="security-tip">Secure / Encrypted Connection</p>
      </div>

      <div className="bottom-features">
        <div className="feature-item">
          <span className="dot">✧</span>
          <div>
            <h4>Your dreams, organized</h4>
            <p>Capture and categorize dreams</p>
          </div>
        </div>
        <div className="feature-item">
          <span className="dot">✦</span>
          <div>
            <h4>Insights & Analytics</h4>
            <p>Understand your subconscious</p>
          </div>
        </div>
        <div className="feature-item">
          <span className="dot">◈</span>
          <div>
            <h4>Secure & Private</h4>
            <p>Your data is always protected</p>
          </div>
        </div>
      </div>
    </div>
  );
}
