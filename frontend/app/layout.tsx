import './globals.css';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Drawing Tool',
  description: 'Create art with color palettes, paint strokes, save drawings, and share them.',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
