<script>
  import { onMount } from "svelte";

  let daftarMateri = $state([]);
  let isLoading = $state(true);
  let adminName = $state("");

  // onMount berjalan di browser (client-side) saat halaman pertama kali dibuka
  onMount(async () => {
    // 1. Cek Kunci Akses (Token)
    const token = localStorage.getItem("jwt_token");
    if (!token) {
      alert("Akses ditolak! Silakan login terlebih dahulu.");
      window.location.href = "/login";
      return;
    }

    adminName = localStorage.getItem("username") || "Admin";
    await fetchMateri();
  });

  // 2. Fungsi Mengambil Data Materi
  async function fetchMateri() {
    try {
      const res = await fetch("http://localhost:8080/api/materi");
      if (res.ok) {
        const result = await res.json();
        daftarMateri = result.data;
      }
    } catch (err) {
      console.error("Gagal mengambil data:", err);
    } finally {
      isLoading = false;
    }
  }

  // 3. Fungsi Menghapus Materi langsung dari Dashboard
  async function hapusMateri(slug, judul) {
    if (!confirm(`Yakin ingin menghapus materi "${judul}"?`)) return;

    const token = localStorage.getItem("jwt_token");
    try {
      const res = await fetch(`http://localhost:8080/api/materi/${slug}`, {
        method: "DELETE",
        headers: {
          Authorization: `Bearer ${token}`, // Sertakan token agar diizinkan backend
        },
      });

      if (res.ok) {
        // Hapus data dari layar tanpa perlu me-refresh halaman
        daftarMateri = daftarMateri.filter((m) => m.slug !== slug);
        alert("Materi berhasil dihapus!");
      } else {
        alert("Gagal menghapus materi. Cek koneksi atau token Anda.");
      }
    } catch (err) {
      alert("Terjadi kesalahan jaringan.");
    }
  }
</script>

<main class="dashboard-container">
  <div class="action-bar">
    <h2>Daftar Materi Course</h2>
    <div class="action-buttons">
      <!-- Tautan ke halaman Trash / Tong Sampah -->
      <a href="/admin/trash" class="btn-trash">🗑️ Tong Sampah</a>
      <!-- Tautan ke halaman upload gambar yang sudah kita buat -->
      <a href="/admin/upload" class="btn-secondary">🖼️ Asset Manager</a>
      <!-- Tautan ke halaman buat materi -->
      <a href="/admin/create" class="btn-primary">➕ Buat Materi Baru</a>
    </div>
  </div>

  {#if isLoading}
    <p class="loading">Memuat data materi...</p>
  {:else}
    <div class="table-wrapper">
      <table class="admin-table">
        <thead>
          <tr>
            <th>No</th>
            <th>Judul Materi</th>
            <th>Deskripsi Singkat</th>
            <th>Aksi (CRUD)</th>
          </tr>
        </thead>
        <tbody>
          {#if daftarMateri.length > 0}
            {#each daftarMateri as materi, i}
              <tr>
                <td style="text-align: center;">{i + 1}</td>
                <td style="font-weight: bold; color: #2c3e50;"
                  >{materi.judul}</td
                >
                <td>{materi.deskripsi.substring(0, 60)}...</td>
                <td class="td-actions">
                  <a
                    href="/materi/{materi.slug}"
                    target="_blank"
                    class="btn-view"
                    title="Lihat">👁️</a
                  >
                  <a
                    href="/admin/edit/{materi.slug}"
                    class="btn-edit"
                    title="Edit">✏️</a
                  >
                  <button
                    onclick={() => hapusMateri(materi.slug, materi.judul)}
                    class="btn-delete"
                    title="Hapus">🗑️</button
                  >
                </td>
              </tr>
            {/each}
          {:else}
            <tr>
              <td colspan="4" style="text-align: center; padding: 30px;"
                >Belum ada materi. Silakan buat materi pertama Anda.</td
              >
            </tr>
          {/if}
        </tbody>
      </table>
    </div>
  {/if}
</main>

<style>
  :global(body) {
    background-color: #f4f6f9;
    margin: 0;
  }
  .dashboard-container {
    max-width: 1000px;
    margin: 40px auto;
    padding: 20px;
    font-family: sans-serif;
  }

  .action-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }
  .action-bar h2 {
    color: #34495e;
    margin: 0;
  }
  .action-buttons {
    display: flex;
    gap: 10px;
  }

  .btn-primary {
    background: #3498db;
    color: white;
    padding: 10px 20px;
    border-radius: 6px;
    text-decoration: none;
    font-weight: bold;
  }
  .btn-primary:hover {
    background: #2980b9;
  }
  .btn-secondary {
    background: #95a5a6;
    color: white;
    padding: 10px 20px;
    border-radius: 6px;
    text-decoration: none;
    font-weight: bold;
  }
  .btn-secondary:hover {
    background: #7f8c8d;
  }

  .table-wrapper {
    background: #fff;
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  }
  .admin-table {
    width: 100%;
    border-collapse: collapse;
  }
  .admin-table th,
  .admin-table td {
    padding: 15px 20px;
    text-align: left;
    border-bottom: 1px solid #ecf0f1;
  }
  .admin-table th {
    background-color: #f8f9fa;
    color: #2c3e50;
    font-weight: bold;
    text-transform: uppercase;
    font-size: 13px;
  }
  .admin-table tr:hover {
    background-color: #f1f8ff;
  }

  .td-actions {
    display: flex;
    gap: 8px;
  }
  .btn-view,
  .btn-edit,
  .btn-delete {
    display: inline-flex;
    justify-content: center;
    align-items: center;
    width: 35px;
    height: 35px;
    border-radius: 6px;
    text-decoration: none;
    border: none;
    cursor: pointer;
    font-size: 16px;
  }
  .btn-view {
    background: #e1f5fe;
    color: #0288d1;
  }
  .btn-edit {
    background: #fff8e1;
    color: #f57c00;
  }
  .btn-delete {
    background: #ffebee;
    color: #c62828;
  }
  .loading {
    text-align: center;
    padding: 50px;
    color: #7f8c8d;
    font-weight: bold;
  }

  .btn-trash {
    background: #34495e;
    color: white;
    padding: 10px 20px;
    border-radius: 6px;
    text-decoration: none;
    font-weight: bold;
    transition: background-color 0.2s;
  }

  .btn-trash:hover {
    background: #2c3e50;
  }
</style>
