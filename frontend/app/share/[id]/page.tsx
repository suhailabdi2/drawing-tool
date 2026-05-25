import type { Metadata } from 'next';

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? 'http://localhost:8080';

export async function generateMetadata({ params }: { params: { id: string } }): Promise<Metadata> {
  return {
    title: `Share drawing ${params.id}`,
  };
}

type Drawing = {
  id: string;
  title: string;
  author: string;
  dataUrl: string;
  createdAt: string;
};

async function fetchDrawing(id: string): Promise<Drawing> {
  const res = await fetch(`${API_BASE}/api/drawings/${id}`, { cache: 'no-store' });
  if (!res.ok) {
    throw new Error('Drawing not found');
  }
  return res.json();
}

export default async function SharePage({ params }: { params: { id: string } }) {
  const drawing = await fetchDrawing(params.id);

  return (
    <main className="share-shell">
      <section className="share-card">
        <h1>{drawing.title}</h1>
        <p className="share-author">{drawing.author || 'Unknown artist'}</p>
        <img src={drawing.dataUrl} alt={drawing.title} />
        <p className="share-date">Created {new Date(drawing.createdAt).toLocaleString()}</p>
        <p className="share-instructions">Share this page with anyone to show your artwork.</p>
      </section>
    </main>
  );
}
