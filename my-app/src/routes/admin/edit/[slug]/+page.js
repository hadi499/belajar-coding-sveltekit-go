// src/routes/admin/edit/[slug]/+page.js
export async function load({ fetch, params }) {
  const res = await fetch(`http://localhost:8080/api/materi/${params.slug}`);
  const result = await res.json();
  return { materi: result.data };
}