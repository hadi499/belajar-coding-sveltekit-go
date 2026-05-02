<script>
  import { onMount } from "svelte";

  let trashList = $state([]);
  let isLoading = $state(true);
  const token =
    typeof window !== "undefined" ? localStorage.getItem("jwt_token") : "";

  onMount(async () => {
    if (!token) {
      window.location.href = "/login";
      return;
    }
    await fetchTrash();
  });

  async function fetchTrash() {
    try {
      const res = await fetch("http://localhost:8080/api/trash/materi", {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (res.ok) {
        const result = await res.json();
        trashList = result.data;
      }
    } catch (err) {
      console.error("Gagal mengambil data trash:", err);
    } finally {
      isLoading = false;
    }
  }

  async function restoreMateri(slug) {
    try {
      const res = await fetch(
        `http://localhost:8080/api/trash/materi/${slug}/restore`,
        {
          method: "PUT",
          headers: { Authorization: `Bearer ${token}` },
        },
      );

      if (res.ok) {
        // Hapus dari daftar trash di layar
        trashList = trashList.filter((m) => m.slug !== slug);
        alert("Materi berhasil dipulihkan ke Dashboard!");
      }
    } catch (err) {
      alert("Terjadi kesalahan saat memulihkan.");
    }
  }

  async function hapusPermanen(slug, judul) {
    if (
      !confirm(
        `Peringatan: "${judul}" akan dihapus SELAMANYA dari database. Lanjutkan?`,
      )
    )
      return;

    try {
      const res = await fetch(
        `http://localhost:8080/api/trash/materi/${slug}/force`,
        {
          method: "DELETE",
          headers: { Authorization: `Bearer ${token}` },
        },
      );

      if (res.ok) {
        trashList = trashList.filter((m) => m.slug !== slug);
        alert("Materi berhasil dihanguskan!");
      }
    } catch (err) {
      alert("Terjadi kesalahan saat menghapus permanen.");
    }
  }
</script>

<main class="trash-container">
  <header class="header">
    <h1>🗑️ Tong Sampah (Trash)</h1>
    <a href="/admin/dashboard" class="btn-back">⬅️ Kembali ke Dashboard</a>
  </header>

  <p class="info-text">
    Materi di bawah ini sudah tidak terlihat oleh murid. Anda bisa memulihkannya
    atau menghapusnya secara permanen.
  </p>

  {#if isLoading}
    <p class="loading">Memeriksa tempat sampah...</p>
  {:else}
    <div class="table-wrapper">
      <table class="trash-table">
        <thead>
          <tr>
            <th>Judul Materi</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {#if trashList.length > 0}
            {#each trashList as materi}
              <tr>
                <td style="font-weight: bold; color: #7f8c8d;"
                  >{materi.judul}</td
                >
                <td class="td-actions">
                  <button
                    onclick={() => restoreMateri(materi.slug)}
                    class="btn-restore">♻️ Pulihkan</button
                  >
                  <button
                    onclick={() => hapusPermanen(materi.slug, materi.judul)}
                    class="btn-force-delete">🔥 Hapus Permanen</button
                  >
                </td>
              </tr>
            {/each}
          {:else}
            <tr>
              <td
                colspan="2"
                style="text-align: center; padding: 30px; color: #2ecc71;"
                >Tempat sampah bersih! ✨</td
              >
            </tr>
          {/if}
        </tbody>
      </table>
    </div>
  {/if}
</main>

<style>
  .trash-container {
    max-width: 900px;
    margin: 40px auto;
    padding: 20px;
    font-family: sans-serif;
  }
  .header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }
  .header h1 {
    color: #2c3e50;
  }
  .btn-back {
    background: #34495e;
    color: white;
    padding: 10px 15px;
    border-radius: 6px;
    text-decoration: none;
    font-weight: bold;
  }
  .btn-back:hover {
    background: #2c3e50;
  }
  .info-text {
    color: #e67e22;
    margin-bottom: 25px;
    font-weight: 500;
  }

  .table-wrapper {
    background: #fff;
    border-radius: 12px;
    overflow: hidden;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
  }
  .trash-table {
    width: 100%;
    border-collapse: collapse;
  }
  .trash-table th,
  .trash-table td {
    padding: 15px 20px;
    text-align: left;
    border-bottom: 1px solid #ecf0f1;
  }
  .trash-table th {
    background-color: #f8f9fa;
    color: #2c3e50;
    font-weight: bold;
  }
  .trash-table tr:hover {
    background-color: #fcfcfc;
  }

  .td-actions {
    display: flex;
    gap: 10px;
  }
  .btn-restore {
    background: #2ecc71;
    color: white;
    border: none;
    padding: 8px 15px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: bold;
    transition: 0.2s;
  }
  .btn-restore:hover {
    background: #27ae60;
  }
  .btn-force-delete {
    background: #e74c3c;
    color: white;
    border: none;
    padding: 8px 15px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: bold;
    transition: 0.2s;
  }
  .btn-force-delete:hover {
    background: #c0392b;
  }
  .loading {
    text-align: center;
    color: #7f8c8d;
    font-weight: bold;
    padding: 40px;
  }
</style>
