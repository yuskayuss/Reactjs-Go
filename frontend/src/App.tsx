import { useState, useEffect } from "react";
import Swal from "sweetalert2";

// Komponen Login
const Login = ({
  onLoginSuccess,
}: {
  onLoginSuccess: (token: string, role: string) => void;
}) => {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError("");

    try {
      const response = await fetch("http://localhost:8081/api/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username, password }),
      });

      if (!response.ok) {
        const errData = await response.json();
        throw new Error(
          errData.error || "Login gagal. Silakan periksa kredensial Anda."
        );
      }

      const data = await response.json();
      localStorage.setItem("jwt_token", data.token);
      localStorage.setItem("user_role", data.role);
      onLoginSuccess(data.token, data.role);
    } catch (e: any) {
      setError(e.message);
      Swal.fire({
        icon: "error",
        title: "Login Gagal",
        text: e.message,
      });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex flex-col items-center justify-center min-h-screen bg-gray-100 p-4">
      <div className="bg-white p-8 rounded-xl shadow-lg w-full max-w-sm text-center">
        <h1 className="text-3xl font-extrabold text-gray-900 mb-6">Login</h1>
        <form onSubmit={handleLogin} className="space-y-4">
          <input
            type="text"
            className="w-full p-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="Username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
          />
          <input
            type="password"
            className="w-full p-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="Password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <button
            type="submit"
            className="w-full py-3 px-4 bg-blue-600 text-white font-bold rounded-lg hover:bg-blue-700 transition duration-300"
            disabled={loading}
          >
            {loading ? "Memproses..." : "Login"}
          </button>
        </form>
        {error && <p className="mt-4 text-red-500">{error}</p>}
      </div>
    </div>
  );
};

// Komponen Dashboard Utama
const Dashboard = ({
  role,
  onLogout,
}: {
  role: string;
  onLogout: () => void;
}) => {
  const [reportData, setReportData] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const fetchProtectedData = async (endpoint: string) => {
    setLoading(true);
    setError("");
    setReportData("");
    try {
      const token = localStorage.getItem("jwt_token");
      const response = await fetch(`http://localhost:8081/api${endpoint}`, {
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        const errData = await response.json();
        throw new Error(
          errData.error || "Gagal mengambil data. Akses ditolak."
        );
      }

      const data = await response.json();
      setReportData(data.message);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  const getRoleTitle = (roleName: string) => {
    switch (roleName) {
      case "admin":
        return "Administrator";
      case "staff_gudang":
        return "Staf Gudang";
      case "staff_purchasing":
        return "Staf Purchasing";
      case "staff_penjualan":
        return "Staf Penjualan";
      case "staff_finance":
        return "Staf Keuangan";
      default:
        return "Pengguna";
    }
  };

  return (
    <div className="flex flex-col min-h-screen bg-gray-100 p-4">
      <header className="bg-white p-4 shadow-md flex justify-between items-center">
        <h1 className="text-2xl font-bold">Halo, {getRoleTitle(role)}!</h1>
        <button
          onClick={onLogout}
          className="py-2 px-4 bg-red-500 text-white font-bold rounded-lg hover:bg-red-600 transition duration-300"
        >
          Logout
        </button>
      </header>
      <main className="flex-1 p-8">
        <div className="bg-white p-6 rounded-xl shadow-lg w-full max-w-4xl mx-auto">
          <h2 className="text-xl font-bold mb-4">Dashboard</h2>
          <div className="grid grid-cols-2 gap-4">
            {(role === "admin" || role === "staff_finance") && (
              <button
                onClick={() => fetchProtectedData("/reports/finance")}
                className="py-4 px-6 bg-green-500 text-white font-bold rounded-lg hover:bg-green-600 transition duration-300"
              >
                Lihat Laporan Keuangan
              </button>
            )}
            {(role === "admin" || role === "staff_penjualan") && (
              <button
                onClick={() => fetchProtectedData("/reports/penjualan")}
                className="py-4 px-6 bg-purple-500 text-white font-bold rounded-lg hover:bg-purple-600 transition duration-300"
              >
                Lihat Laporan Penjualan
              </button>
            )}
            {(role === "admin" || role === "staff_gudang") && (
              <button
                onClick={() => fetchProtectedData("/inventory")}
                className="py-4 px-6 bg-yellow-500 text-white font-bold rounded-lg hover:bg-yellow-600 transition duration-300"
              >
                Lihat Inventaris Gudang
              </button>
            )}
            {(role === "admin" || role === "staff_purchasing") && (
              <button
                onClick={() => fetchProtectedData("/purchasing/orders")}
                className="py-4 px-6 bg-teal-500 text-white font-bold rounded-lg hover:bg-teal-600 transition duration-300"
              >
                Buat Pesanan Pembelian
              </button>
            )}
            {role === "admin" && (
              <button
                onClick={() => fetchProtectedData("/dashboard/admin")}
                className="py-4 px-6 bg-blue-500 text-white font-bold rounded-lg hover:bg-blue-600 transition duration-300"
              >
                Lihat Dashboard Admin
              </button>
            )}
          </div>
          {loading && (
            <p className="mt-4 text-center text-gray-500">Memuat data...</p>
          )}
          {error && <p className="mt-4 text-red-500 text-center">{error}</p>}
          {reportData && (
            <div className="mt-6 p-4 bg-gray-50 rounded-lg border border-gray-200">
              <h3 className="font-bold text-gray-800">Hasil:</h3>
              <p className="mt-2 text-gray-600">{reportData}</p>
            </div>
          )}
        </div>
      </main>
    </div>
  );
};

// Komponen Aplikasi Utama
const App = () => {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [userRole, setUserRole] = useState("");

  useEffect(() => {
    // Periksa token dan peran di localStorage saat aplikasi dimuat
    const token = localStorage.getItem("jwt_token");
    const role = localStorage.getItem("user_role");
    if (token && role) {
      setIsAuthenticated(true);
      setUserRole(role);
    }
  }, []);

  const handleLogin = (token: string, role: string) => {
    setIsAuthenticated(true);
    setUserRole(role);
  };

  const handleLogout = () => {
    localStorage.removeItem("jwt_token");
    localStorage.removeItem("user_role");
    setIsAuthenticated(false);
    setUserRole("");
  };

  return (
    <div>
      {isAuthenticated ? (
        <Dashboard role={userRole} onLogout={handleLogout} />
      ) : (
        <Login onLoginSuccess={handleLogin} />
      )}
    </div>
  );
};

export default App;
