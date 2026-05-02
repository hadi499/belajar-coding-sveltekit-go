<script>
  import { onMount } from "svelte";

  // Svelte 5: Menangkap isi konten dari halaman-halaman lain (Home, Login, dll)
  let { children } = $props();

  let isLoggedIn = $state(false);
  let adminName = $state("");

  // Mengecek status login setiap kali aplikasi dimuat di browser
  onMount(() => {
    const token = localStorage.getItem("jwt_token");
    if (token) {
      isLoggedIn = true;
      adminName = localStorage.getItem("username") || "Admin";
    }
  });

  async function logout() {
    const token = localStorage.getItem("jwt_token");

    // 1. Jika ada token, beritahu backend untuk mem-blacklist token ini
    if (token) {
      try {
        await fetch("http://localhost:8080/api/logout", {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            "Content-Type": "application/json",
          },
        });
      } catch (err) {
        console.error("Gagal mengirim request logout ke backend:", err);
      }
    }

    // 2. Hapus sesi di sisi frontend (browser) seperti biasa
    localStorage.removeItem("jwt_token");
    localStorage.removeItem("username");
    isLoggedIn = false;

    // 3. Arahkan kembali ke halaman login
    window.location.href = "/login";
  }
</script>

<!-- Navbar -->
<nav class="navbar">
  <div class="nav-container">
    <!-- Bagian Kiri: Logo / Nama Web -->
    <div class="nav-brand">
      <a href="/">🚀 Belajar Coding</a>
    </div>

    <!-- Bagian Kanan: Menu Navigasi -->
    <div class="nav-menu">
      <a href="/" class="nav-link">Beranda</a>
      <a href="/python" class="nav-link">Python</a>

      {#if isLoggedIn}
        <!-- Menu khusus Admin (muncul kalau sudah login) -->
        <a href="/admin/dashboard" class="nav-link dashboard-link"
          >⚙️ Dashboard</a
        >
        <span class="user-greeting">Halo, <strong>{adminName}</strong></span>
        <button onclick={logout} class="btn-nav-logout">Logout</button>
      {:else}
        <!-- Tombol Login untuk publik -->
        <a href="/login" class="nav-link btn-nav-login">🔐 Login Admin</a>
      {/if}
    </div>
  </div>
</nav>

<!-- Tempat di mana halaman-halaman lain (Home, Detail, Dashboard) akan dimuat -->
<div class="app-content">
  {@render children()}
</div>

<style>
  /* Reset dasar agar tidak ada ruang kosong di pinggir layar */
  :global(body) {
    margin: 0;
    padding: 0;
    font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
    background-color: #f4faff;
  }

  /* Styling Navbar */
  .navbar {
    background-color: #ffffff;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
    position: sticky; /* Membuat navbar tetap di atas saat di-scroll */
    top: 0;
    z-index: 1000; /* Memastikan navbar selalu menutupi elemen di bawahnya */
  }

  .nav-container {
    max-width: 1200px;
    margin: 0 auto;
    padding: 15px 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .nav-brand a {
    font-size: 22px;
    font-weight: bold;
    color: #0056b3;
    text-decoration: none;
    letter-spacing: 0.5px;
  }

  .nav-menu {
    display: flex;
    align-items: center;
    gap: 20px;
  }

  .nav-link {
    text-decoration: none;
    color: #555;
    font-weight: 500;
    font-size: 15px;
    transition: color 0.2s;
  }

  .nav-link:hover {
    color: #0056b3;
  }

  .dashboard-link {
    color: #e67e22;
    font-weight: bold;
  }

  .dashboard-link:hover {
    color: #d35400;
  }

  .user-greeting {
    color: #7f8c8d;
    font-size: 14px;
    border-left: 1px solid #ddd;
    padding-left: 20px;
  }

  .btn-nav-login {
    background-color: #f8f9fa;
    border: 1px solid #ddd;
    padding: 8px 15px;
    border-radius: 6px;
    color: #333;
  }

  .btn-nav-login:hover {
    background-color: #e9ecef;
    color: #333;
  }

  .btn-nav-logout {
    background-color: #ff4757;
    color: white;
    border: none;
    padding: 8px 15px;
    border-radius: 6px;
    cursor: pointer;
    font-weight: bold;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .btn-nav-logout:hover {
    background-color: #ff6b81;
  }

  /* Ruang bernafas untuk konten di bawah navbar */
  .app-content {
    min-height: calc(100vh - 70px);
  }
</style>
