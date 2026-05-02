<script>
  import { navigating } from "$app/stores";
  let { data } = $props();

  function potongText(text, panjang) {
    if (!text) return "";
    if (text.length <= panjang) return text;

    return text.slice(0, panjang).split(" ").slice(0, -1).join(" ") + "...";
  }
</script>

<main class="home-container">
  <header>
    <h1>🚀 Daftar Materi Belajar Coding</h1>
    <p>Pilih materi di bawah ini untuk mulai belajar!</p>
  </header>

  <div class="materi-list">
    {#if $navigating}
      <p style="text-align:center;">⏳ Loading...</p>
    {:else if data.daftarMateri && data.daftarMateri.length > 0}
      {#each data.daftarMateri as materi, i}
        <div class="materi-wrapper">
          <a href="/materi/{materi.slug}" class="materi-card">
            <h2>{i + 1}. {materi.judul}</h2>
            <p>{potongText(materi.deskripsi, 100)}</p>
            <span class="btn-mulai">Mulai Belajar →</span>
          </a>
        </div>
      {/each}
    {:else}
      <p style="text-align: center; color: #e74c3c; font-weight: bold;">
        Belum ada materi.
      </p>
    {/if}
  </div>
</main>

<style>
  .home-container {
    max-width: 800px;
    margin: 0 auto;
    padding: 40px 20px;
    font-family: sans-serif;
  }

  header {
    text-align: center;
    margin-bottom: 40px;
  }

  .materi-list {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  /* Wrapper diset relative agar tombol edit bisa melayang di dalamnya */
  .materi-wrapper {
    position: relative;
  }

  .materi-card {
    display: block;
    padding: 25px;
    border: 1px solid #ddd;
    border-radius: 12px;
    text-decoration: none;
    color: #333;
    transition: 0.2s;
    background: #fff;
  }
  .materi-card:hover {
    transform: translateY(-3px);
    box-shadow: 0 8px 15px rgba(0, 0, 0, 0.1);
    border-color: #007bff;
  }
  .materi-card h2 {
    margin: 0 0 10px 0;
    color: #007bff;
    padding-right: 60px; /* Memberi ruang agar teks tidak tertabrak tombol edit */
  }
  .btn-mulai {
    display: inline-block;
    margin-top: 15px;
    font-weight: bold;
    color: #007bff;
  }
</style>
