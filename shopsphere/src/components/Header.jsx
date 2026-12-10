
import { useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

function Header({
  search,
  setSearch,
  cartCount,
  wishlistCount,
  setSelectedCategory,
  theme,
  toggleTheme,
}) {
  const navigate = useNavigate();
  const { user, isAuthenticated, logout } = useAuth();

  function goHome() {
    navigate("/");
    setSelectedCategory("All");
    setSearch("");
  }

  function handleLogout() {
    logout();
    navigate("/");
  }

  const isCustomer = isAuthenticated && user?.role !== "admin";
  const isAdmin = isAuthenticated && user?.role === "admin";

  return (
    <header className="navbar">
      <h2 className="logo" onClick={goHome}>
        ShopSphere<span>.</span>
      </h2>

      <input
        className="search"
        type="text"
        placeholder="Search for products, brands and more"
        value={search}
        onChange={(e) => {
          setSearch(e.target.value);
          navigate("/");
        }}
      />

      {!isAuthenticated ? (
        <>
          <button
            className="login-btn"
            onClick={() => navigate("/login")}
          >
            Login
          </button>

          <button
            className="signup-btn"
            onClick={() => navigate("/register")}
          >
            Sign Up
          </button>
        </>
      ) : (
        <>
          {isCustomer && (
            <button
              className="orders-btn"
              onClick={() => navigate("/orders")}
            >
              📦 My Orders
            </button>
          )}

          {isAdmin && (
            <button
              className="orders-btn"
              onClick={() => navigate("/admin")}
            >
              ⚙️ Admin Dashboard
            </button>
          )}

          <button className="login-btn" onClick={handleLogout}>
            Logout
          </button>
        </>
      )}

      <button className="theme-btn" onClick={toggleTheme}>
        {theme === "light" ? "🌙 Dark Mode" : "☀️ Light Mode"}
      </button>

      {isCustomer && (
        <>
          <button
            className="wishlist-btn"
            onClick={() => navigate("/wishlist")}
          >
            ❤️ Wishlist ({wishlistCount})
          </button>

          <button
            className="cart-btn"
            onClick={() => navigate("/cart")}
          >
            🛒 Cart ({cartCount})
          </button>
        </>
      )}
    </header>
  );
}

export default Header;
