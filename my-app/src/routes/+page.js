// src/routes/+page.js
export async function load({ fetch }) {
  try {
    // Memanggil API GetMateriAll dari Golang
    const res = await fetch('http://localhost:8080/api/materi');

    if (res.ok) {
      const result = await res.json();
      return {
        // Menyediakan data daftar materi ke frontend
        daftarMateri: result.data
      };
    }

    return { daftarMateri: [] };
  } catch (err) {
    console.error("Gagal terhubung ke API Golang:", err);
    return { daftarMateri: [] };
  }
}