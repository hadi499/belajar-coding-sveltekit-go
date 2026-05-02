<script>
  import { onMount } from "svelte";

  let files = $state(null);
  let statusUpload = $state("");

  // State baru untuk menampung galeri dari database
  let galeri = $state([]);
  let isLoading = $state(true);

  // Ambil token JWT untuk otorisasi
  const token =
    typeof window !== "undefined" ? localStorage.getItem("jwt_token") : "";

  onMount(async () => {
    if (!token) {
      window.location.href = "/login";
      return;
    }
    await muatGaleri();
  });

  // Fungsi mengambil daftar gambar dari database
  async function muatGaleri() {
    try {
      const res = await fetch("http://localhost:8080/api/images", {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (res.ok) {
        const result = await res.json();
        galeri = result.data;
      }
    } catch (err) {
      console.error("Gagal memuat galeri:", err);
    } finally {
      isLoading = false;
    }
  }

  // Fungsi Upload Gambar
  async function prosesUpload() {
    if (!files || files.length === 0) return;

    statusUpload = "Sedang mengunggah... ⏳";
    const formData = new FormData();
    formData.append("image", files[0]);

    try {
      const respon = await fetch("http://localhost:8080/api/upload", {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` }, // Token wajib disertakan
        body: formData,
      });

      if (respon.ok) {
        const result = await respon.json();
        statusUpload = "Berhasil diunggah! ✅";
        files = null; // Kosongkan form

        // Tambahkan gambar baru ke tampilan galeri tanpa harus refresh halaman
        galeri = [result.data, ...galeri];
      } else {
        const errData = await respon.json();
        statusUpload = "Gagal: " + errData.error;
      }
    } catch (err) {
      statusUpload = "Terjadi kesalahan jaringan ❌";
    }
  }

  // Fungsi untuk menghapus gambar
  async function hapusGambar(id, namaFile) {
    if (
      !confirm(
        `Yakin ingin menghapus file "${namaFile}" secara permanen? File fisik di server juga akan hilang!`,
      )
    ) {
      return;
    }

    try {
      const respon = await fetch(`http://localhost:8080/api/images/${id}`, {
        method: "DELETE",
        headers: { Authorization: `Bearer ${token}` },
      });

      if (respon.ok) {
        // Hapus gambar dari tampilan UI secara reaktif tanpa perlu refresh halaman
        galeri = galeri.filter((item) => item.id !== id);
        alert("Gambar berhasil dihapus permanen!");
      } else {
        const errData = await respon.json();
        alert("Gagal menghapus: " + errData.error);
      }
    } catch (err) {
      alert("Terjadi kesalahan jaringan ❌");
      console.error(err);
    }
  }

  function salinKeClipboard(url) {
    navigator.clipboard.writeText(url);
    alert("URL disalin!\n" + url);
  }
</script>

<main class="media-container">
  <div class="upload-section">
    <h2>🖼️ Media Library</h2>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        prosesUpload();
      }}
    >
      <div class="drop-zone">
        <input type="file" bind:files accept="image/*" required />
      </div>
      <button type="submit" class="btn-upload">Unggah Gambar Baru</button>
    </form>
    <p class="status">{statusUpload}</p>
  </div>

  <div class="gallery-section">
    <h3>Riwayat Gambar Tersimpan</h3>

    {#if isLoading}
      <p>Memuat galeri...</p>
    {:else if galeri.length === 0}
      <p class="empty-state">Belum ada gambar yang diunggah.</p>
    {:else}
      <div class="grid-gallery">
        {#each galeri as item}
          <div class="card-image">
            <div class="img-wrapper">
              <img src={item.url} alt={item.nama_file} loading="lazy" />
            </div>
            <div class="card-actions">
              <button
                onclick={() => salinKeClipboard(item.url)}
                class="btn-copy"
              >
                📋 Salin URL
              </button>
              <button
                onclick={() => hapusGambar(item.id, item.nama_file)}
                class="btn-del-img"
                title="Hapus Permanen"
              >
                🗑️
              </button>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</main>

<style>
  .media-container {
    max-width: 1000px;
    margin: 40px auto;
    padding: 0 20px;
    font-family: sans-serif;
  }

  .upload-section {
    background: #fff;
    padding: 30px;
    border-radius: 12px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
    margin-bottom: 40px;
    text-align: center;
  }
  .drop-zone {
    border: 2px dashed #3498db;
    padding: 30px 20px;
    border-radius: 8px;
    margin-bottom: 15px;
    background: #f7f9fa;
  }
  .btn-upload {
    background-color: #3498db;
    color: white;
    border: none;
    padding: 12px 25px;
    border-radius: 6px;
    font-weight: bold;
    cursor: pointer;
  }
  .btn-upload:hover {
    background-color: #2980b9;
  }
  .status {
    margin-top: 10px;
    font-weight: bold;
    color: #555;
  }

  .gallery-section h3 {
    border-bottom: 2px solid #ecf0f1;
    padding-bottom: 10px;
    color: #2c3e50;
  }
  .empty-state {
    text-align: center;
    color: #7f8c8d;
    font-style: italic;
    padding: 20px;
  }

  .grid-gallery {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 20px;
    margin-top: 20px;
  }
  .card-image {
    background: #fff;
    border-radius: 8px;
    border: 1px solid #e0e0e0;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    transition: transform 0.2s;
  }
  .card-image:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 15px rgba(0, 0, 0, 0.1);
  }

  .img-wrapper {
    height: 150px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #f8f9fa;
    overflow: hidden;
  }
  .img-wrapper img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }

  .card-actions {
    display: flex; /* Mengubah jadi flex agar tombol sejajar */
    gap: 8px;
    padding: 10px;
    background: #fdfdfd;
    border-top: 1px solid #eee;
  }

  .btn-copy {
    flex: 1; /* Tombol copy memakan sisa ruang */
    background: #ecf0f1;
    border: none;
    padding: 8px;
    border-radius: 4px;
    color: #2c3e50;
    font-weight: bold;
    cursor: pointer;
    font-size: 13px;
    transition: 0.2s;
  }
  .btn-copy:hover {
    background: #dcdde1;
  }

  .btn-del-img {
    background: #f55a5a;

    border: none;
    padding: 8px 12px;
    border-radius: 4px;
    cursor: pointer;
    font-size: 14px;
    transition: 0.2s;
  }
  .btn-del-img:hover {
    background: #e9142a;
  }
</style>
