<script>
  import { goto } from "$app/navigation";
  let { data } = $props();

  // 1. Buat wadah state kosong terlebih dahulu.
  // Ini menghindari peringatan Svelte karena kita tidak langsung memasukkan 'data' ke sini.
  let formMateri = $state({
    judul: "",
    deskripsi: "",
    kode_html: "",
  });

  // 2. Gunakan $effect untuk "meng-copy-paste" data dari server ke dalam wadah form.
  // Sintaks '{ ...data.materi }' (Spread Operator) akan membuat salinan yang aman.
  $effect(() => {
    if (data && data.materi) {
      formMateri = { ...data.materi };
    }
  });

  const token =
    typeof window !== "undefined" ? localStorage.getItem("jwt_token") : "";

  async function updateMateri() {
    const res = await fetch(
      `http://localhost:8080/api/materi/${data.materi.slug}`,
      {
        method: "PUT",
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          judul: formMateri.judul,
          deskripsi: formMateri.deskripsi,
          kode_html: formMateri.kode_html,
        }),
      },
    );

    if (res.ok) {
      alert("Berhasil diperbarui!");
      goto("/admin/dashboard"); // Kembali ke halaman utama
    }
  }

  async function hapusMateri() {
    if (!confirm("Yakin ingin menghapus materi ini?")) return;

    const res = await fetch(
      `http://localhost:8080/api/materi/${data.materi.slug}`,
      {
        method: "DELETE",
        headers: {
          Authorization: `Bearer ${token}`,
        },
      },
    );

    if (res.ok) {
      alert("Materi berhasil dihapus.");
      goto("/admin/dashboard");
    }
  }
</script>

<main class="admin-container">
  <div class="header-edit">
    <h2>Edit Materi: {data.materi.judul}</h2>
    <button class="btn-delete" onclick={hapusMateri}>🗑️ Hapus Materi</button>
  </div>

  <form
    onsubmit={(e) => {
      e.preventDefault();
      updateMateri();
    }}
  >
    <div class="form-group">
      <label for="title">Judul Materi:</label>
      <input type="text" id="title" bind:value={formMateri.judul} required />
    </div>

    <div class="form-group">
      <label for="description">Deskripsi:</label>
      <textarea id="description" bind:value={formMateri.deskripsi} required
      ></textarea>
    </div>

    <div class="form-group">
      <label for="source-code">Source Code:</label>
      <textarea
        id="source-code"
        bind:value={formMateri.kode_html}
        rows="15"
        class="code-font"
        required
      ></textarea>
    </div>

    <div class="action-buttons">
      <button type="submit" class="btn-save">💾 Simpan Perubahan</button>
      <a href="/admin/dashboard" class="btn-cancel">Batal</a>
    </div>
  </form>
</main>

<style>
  .admin-container {
    max-width: 800px;
    margin: 40px auto;
    padding: 30px;
    background: #fff;
    border-radius: 12px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
    font-family: sans-serif;
  }

  .header-edit {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 30px;
    border-bottom: 2px solid #eee;
    padding-bottom: 15px;
  }

  .form-group {
    margin-bottom: 20px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  label {
    font-weight: bold;
    color: #333;
  }
  input,
  textarea {
    padding: 12px;
    border: 1px solid #ddd;
    border-radius: 6px;
    font-size: 16px;
  }

  .code-font {
    font-family: "Consolas", monospace;
    background: #f8f9fa;
  }

  .action-buttons {
    display: flex;
    gap: 15px;
    margin-top: 20px;
  }

  .btn-save {
    flex: 2;
    padding: 15px;
    background: #2ecc71;
    color: white;
    border: none;
    border-radius: 6px;
    font-weight: bold;
    cursor: pointer;
  }
  .btn-delete {
    background: #e74c3c;
    color: white;
    border: none;
    padding: 10px 15px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: bold;
  }
  .btn-cancel {
    flex: 1;
    text-align: center;
    padding: 15px;
    background: #bdc3c7;
    color: white;
    text-decoration: none;
    border-radius: 6px;
    font-weight: bold;
  }

  .btn-save:hover {
    background: #27ae60;
  }
  .btn-delete:hover {
    background: #c0392b;
  }
</style>
