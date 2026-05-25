"use client";

import { useEffect, useRef, useState } from 'react';
import CanvasEditor, { CanvasHandle } from '../components/CanvasEditor';

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';
const TOKEN_KEY = 'drawing-tool-token';

type User = {
  id: number;
  name: string;
  email: string;
  createdAt: string;
};

type Drawing = {
  id: number;
  title: string;
  author: string;
  dataUrl: string;
  createdAt: string;
};

type AuthResponse = {
  token: string;
  user: User;
};

export default function Home() {
  const canvasRef = useRef<CanvasHandle | null>(null);
  const [drawings, setDrawings] = useState<Drawing[]>([]);
  const [user, setUser] = useState<User | null>(null);
  const [title, setTitle] = useState('My Painting');
  const [status, setStatus] = useState('');
  const [copyMessage, setCopyMessage] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [name, setName] = useState('');
  const [authMode, setAuthMode] = useState<'login' | 'register'>('login');
  const [authMessage, setAuthMessage] = useState('');

  useEffect(() => {
    const token = getToken();
    if (token) {
      fetchMe(token);
    }
  }, []);

  const getToken = () => {
    if (typeof window === 'undefined') return null;
    return window.localStorage.getItem(TOKEN_KEY);
  };

  const setToken = (token: string) => {
    window.localStorage.setItem(TOKEN_KEY, token);
  };

  const clearToken = () => {
    window.localStorage.removeItem(TOKEN_KEY);
  };

  const fetchMe = async (token: string) => {
    try {
      const res = await fetch(`${API_BASE}/api/auth/me`, {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });
      if (!res.ok) {
        clearToken();
        setUser(null);
        return;
      }
      const currentUser = (await res.json()) as User;
      setUser(currentUser);
      fetchDrawings(token);
    } catch (error) {
      console.error(error);
      clearToken();
      setUser(null);
    }
  };

  const fetchDrawings = async (token?: string | null) => {
    try {
      const headers = token ? { Authorization: `Bearer ${token}` } : undefined;
      const res = await fetch(`${API_BASE}/api/drawings`, { headers });
      if (!res.ok) throw new Error('Unable to fetch drawings');
      const data = (await res.json()) as Drawing[];
      setDrawings(data);
    } catch (error) {
      console.error(error);
      setDrawings([]);
    }
  };

  const handleAuth = async () => {
    setAuthMessage('');
    if (!email || !password) {
      setAuthMessage('Please enter your email and password.');
      return;
    }
    if (authMode === 'register' && !name) {
      setAuthMessage('Please enter your name.');
      return;
    }

    const payload: Record<string, string> = {
      email,
      password,
    };
    if (authMode === 'register') {
      payload.name = name;
    }

    try {
      const res = await fetch(`${API_BASE}/api/auth/${authMode}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      });
      if (!res.ok) {
        const message = await res.text();
        throw new Error(message || 'Authentication failed');
      }
      const data = (await res.json()) as AuthResponse;
      setToken(data.token);
      setUser(data.user);
      setEmail('');
      setPassword('');
      setName('');
      setAuthMessage('');
      setStatus(`Welcome back, ${data.user.name}!`);
      fetchDrawings(data.token);
    } catch (error) {
      console.error(error);
      setAuthMessage((error as Error).message || 'Authentication error');
    }
  };

  const logout = () => {
    clearToken();
    setUser(null);
    setDrawings([]);
    setStatus('Logged out.');
  };

  const saveDrawing = async () => {
    if (!user) {
      setStatus('Please login to save drawings to the cloud.');
      return;
    }

    const dataUrl = canvasRef.current?.toDataUrl();
    if (!dataUrl) {
      setStatus('Please draw something before saving.');
      return;
    }

    setStatus('Saving drawing...');
    const token = getToken();
    if (!token) {
      setStatus('Please login to save drawings.');
      return;
    }

    try {
      const res = await fetch(`${API_BASE}/api/drawings`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ title, dataUrl }),
      });
      if (!res.ok) {
        const text = await res.text();
        throw new Error(text || 'Save failed');
      }
      const saved = (await res.json()) as Drawing;
      setDrawings((prev) => [saved, ...prev]);
      setStatus('Drawing saved successfully!');
      canvasRef.current?.clear();
    } catch (error) {
      console.error(error);
      setStatus((error as Error).message || 'Save failed. Check backend connection.');
    }
  };

  const copyShareLink = async (id: number) => {
    const shareUrl = `${window.location.origin}/share/${id}`;
    await navigator.clipboard.writeText(shareUrl);
    setCopyMessage('Share link copied!');
    window.setTimeout(() => setCopyMessage(''), 2500);
  };

  return (
    <main className="page-shell">
      <header className="page-header">
        <div className="hero-card">
          <div className="hero-badge">Drawing Studio</div>
          <h1>Create vibrant paintings with rhythm, color, and cloud backup.</h1>
          <p>Log in to save your work, access it from anywhere, and share it instantly.</p>
        </div>
        <div className="auth-card">
          {user ? (
            <div className="user-card">
              <div>
                <span className="user-label">Signed in as</span>
                <strong>{user.name}</strong>
                <p>{user.email}</p>
              </div>
              <div className="user-actions">
                <button className="secondary-button" onClick={logout} type="button">
                  Logout
                </button>
                <button className="secondary-button" type="button" onClick={() => setStatus('Your saved drawings are listed to the right.')}>Your cloud gallery</button>
              </div>
            </div>
          ) : (
            <div className="auth-card-content">
              <div className="auth-header">
                <div>
                  <h2>Cloud login</h2>
                  <p>Sign in or register to store drawings securely in Postgres.</p>
                </div>
              </div>
              <div className="auth-tabs">
                <button
                  type="button"
                  className={authMode === 'login' ? 'tab-button active' : 'tab-button'}
                  onClick={() => setAuthMode('login')}
                >
                  Login
                </button>
                <button
                  type="button"
                  className={authMode === 'register' ? 'tab-button active' : 'tab-button'}
                  onClick={() => setAuthMode('register')}
                >
                  Register
                </button>
              </div>
              <div className="auth-fields">
                {authMode === 'register' && (
                  <label>
                    Name
                    <input value={name} onChange={(event) => setName(event.target.value)} placeholder="Your full name" />
                  </label>
                )}
                <label>
                  Email
                  <input type="email" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="you@example.com" />
                </label>
                <label>
                  Password
                  <input type="password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="••••••••" />
                </label>
              </div>
              <div className="auth-footer">
                <button className="primary-button" type="button" onClick={handleAuth}>
                  {authMode === 'login' ? 'Login' : 'Create account'}
                </button>
                {authMessage ? <p className="auth-message">{authMessage}</p> : null}
              </div>
            </div>
          )}
        </div>
      </header>

      <div className="page-content">
        <section className="editor-panel">
          <div className="toolbar">
            <div className="toolbar-group">
              <label>
                Title
                <input value={title} onChange={(event) => setTitle(event.target.value)} />
              </label>
            </div>
            <button className="primary-button" onClick={saveDrawing} disabled={!user}>
              {user ? 'Save Drawing' : 'Login to save'}
            </button>
          </div>

          <CanvasEditor ref={canvasRef} />
          <p className="status-message">{status}</p>
        </section>

        <aside className="gallery-panel">
          <div className="gallery-header">
            <div>
              <h2>Saved Drawings</h2>
              <p>{drawings.length} drawing{drawings.length === 1 ? '' : 's'} stored</p>
            </div>
          </div>
          {copyMessage ? <div className="toast">{copyMessage}</div> : null}
          <div className="drawing-list">
            {drawings.length === 0 && <p className="empty-state">No drawings stored yet. Save your first piece after logging in.</p>}
            {drawings.map((drawing) => (
              <article key={drawing.id} className="drawing-card">
                <img src={drawing.dataUrl} alt={drawing.title} />
                <div className="drawing-meta">
                  <strong>{drawing.title}</strong>
                  <span>{drawing.author}</span>
                  <span>{new Date(drawing.createdAt).toLocaleString()}</span>
                </div>
                <div className="card-actions">
                  <a className="view-link" href={`/share/${drawing.id}`}>View</a>
                  <button className="secondary-button" type="button" onClick={() => copyShareLink(drawing.id)}>
                    Copy link
                  </button>
                </div>
              </article>
            ))}
          </div>
        </aside>
      </div>
    </main>
  );
}
