// src/routes/materi/[slug]/+page.js
import { error } from '@sveltejs/kit';

export async function load({ fetch, params }) {
  try {
    // Memanggil API GetMateri dari Golang berdasarkan slug
    const res = await fetch(`http://localhost:8080/api/materi/${params.slug}`);

    if (res.ok) {
      const result = await res.json();
      return {
        materiAktif: result.data
      };
    }

    // Jika API mengembalikan 404
    error(404, 'Materi tidak ditemukan di database');

  } catch (err) {
    console.error("Gagal terhubung ke API Golang:", err);
    error(500, 'Gagal terhubung ke server');
  }
}