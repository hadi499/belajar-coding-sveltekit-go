<script>
  // Bungkus nilai awal dengan $state() agar menjadi reaktif
  let judul = $state("");
  let deskripsi = $state("");
  let kodeHtml = $state("");

  // Fungsi yang dipanggil saat form disubmit
  async function simpanMateri() {
    try {
      const token = localStorage.getItem("jwt_token");
      const respon = await fetch("http://localhost:8080/api/materi", {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          judul: judul,
          deskripsi: deskripsi,
          kode_html: kodeHtml, // Pastikan key JSON sesuai dengan struct Golang
        }),
      });

      if (respon.ok) {
        alert("Materi berhasil ditambahkan ke database!");

        // Kosongkan form kembali setelah berhasil disimpan
        judul = "";
        deskripsi = "";
        kodeHtml = "";
      } else {
        const errData = await respon.json();
        alert("Gagal menyimpan materi: " + errData.error);
      }
    } catch (err) {
      alert("Terjadi kesalahan jaringan.");
      console.error(err);
    }
  }
</script>

<main class="admin-container">
  <h2>Buat Materi Baru</h2>

  <form
    onsubmit={(e) => {
      e.preventDefault();
      simpanMateri();
    }}
  >
    <div class="form-group">
      <label>Judul Materi:</label>
      <input
        type="text"
        bind:value={judul}
        required
        placeholder="Contoh: Kotak Ajaib"
      />
    </div>

    <div class="form-group">
      <label>Deskripsi Singkat:</label>
      <textarea
        bind:value={deskripsi}
        required
        placeholder="Materi tentang event klik..."
      ></textarea>
    </div>

    <div class="form-group">
      <label>Source Code (HTML/CSS/JS):</label>
      <textarea
        bind:value={kodeHtml}
        rows="15"
        required
        placeholder="<!DOCTYPE html>..."
      ></textarea>
    </div>

    <button type="submit" class="btn-submit">Simpan Materi</button>
  </form>
</main>

<style>
  /* Sedikit CSS tambahan agar form admin tampil rapi */
  .admin-container {
    max-width: 800px;
    margin: 40px auto;
    padding: 30px;
    background: #fff;
    border-radius: 10px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.05);
    font-family: sans-serif;
  }

  h2 {
    color: #2c3e50;
    margin-bottom: 25px;
    text-align: center;
  }

  .form-group {
    margin-bottom: 20px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  label {
    font-weight: bold;
    color: #34495e;
  }

  input,
  textarea {
    padding: 12px;
    border: 1px solid #ccc;
    border-radius: 6px;
    font-size: 16px;
    font-family: inherit;
  }

  /* Menggunakan font monospace khusus untuk input kode */
  textarea[rows="15"] {
    font-family: "Consolas", monospace;
    background-color: #fafafa;
    line-height: 1.5;
  }

  input:focus,
  textarea:focus {
    border-color: #3498db;
    outline: none;
    box-shadow: 0 0 0 2px rgba(52, 152, 219, 0.2);
  }

  .btn-submit {
    width: 100%;
    padding: 15px;
    background-color: #2ecc71;
    color: white;
    border: none;
    border-radius: 6px;
    font-size: 18px;
    font-weight: bold;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .btn-submit:hover {
    background-color: #27ae60;
  }
</style>
