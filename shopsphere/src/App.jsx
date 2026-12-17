import { useState, useContext, useEffect } from "react";
import { Routes, Route } from "react-router-dom";
import ResetPassword from "./pages/ResetPassword";
import { ShopContext } from "./context/ShopContext";
import "./App.css";
import Header from "./components/Header";
import Footer from "./components/Footer";
import Cart from "./components/Cart";
import Wishlist from "./components/Wishlist";
import Home from "./pages/Home";
import Login from "./pages/Login";
import Register from "./pages/Register";
import ProductDetails from "./pages/ProductDetails";
import Checkout from "./pages/Checkout";
import Payment from "./pages/Payment";
import OrderSuccess from "./pages/OrderSuccess";
import OrderHistory from "./pages/OrderHistory";
import AdminOrders from "./pages/AdminOrders";
import ForgotPassword from "./pages/ForgotPassword";
function App() {
  const {
    cart,
    wishlist,
    addToCart,
    increaseQuantity,
    decreaseQuantity,
    removeFromCart,
    toggleWishlist,
    moveToWishlist,
    cartCount,
    cartTotal,
    products,
    loading,
    error,
  } = useContext(ShopContext);
  const [theme, setTheme] = useState(() => {
    return localStorage.getItem("shopsphere-theme") || "light";
  });

  useEffect(() => {
    localStorage.setItem("shopsphere-theme", theme);
  }, [theme]);

  function toggleTheme() {
    setTheme((currentTheme) => (currentTheme === "light" ? "dark" : "light"));
  }
  //const navigate = useNavigate();
  const [search, setSearch] = useState("");
  const [selectedCategory, setSelectedCategory] = useState("All");

  const [currentPage, setCurrentPage] = useState(1);
  const productsPerPage = 10;
  function handleSearchChange(value) {
    setSearch(value);
    setCurrentPage(1);
  }

  function handleCategoryChange(category) {
    setSelectedCategory(category);
    setCurrentPage(1);
  }

  // Filter products by search and category
  const filteredProducts = products.filter((product) => {
    const matchesSearch =
      product.name.toLowerCase().includes(search.toLowerCase()) ||
      product.category.toLowerCase().includes(search.toLowerCase());

    const matchesCategory =
      selectedCategory === "All" || product.category === selectedCategory;

    return matchesSearch && matchesCategory;
  });
  const totalPages = Math.ceil(filteredProducts.length / productsPerPage);

  const startIndex = (currentPage - 1) * productsPerPage;

  const currentProducts = filteredProducts.slice(
    startIndex,
    startIndex + productsPerPage,
  );
  const categories = [
    { name: "Fashion", emoji: "👟" },
    { name: "Electronics", emoji: "🎧" },
    { name: "Home & Living", emoji: "💡" },
    { name: "Beauty", emoji: "✨" },
  ];

  return (
    <div className="app" data-theme={theme}>
      <Header
        search={search}
        setSearch={handleSearchChange}
        cartCount={cartCount}
        wishlistCount={wishlist.length}
        setSelectedCategory={handleCategoryChange}
        theme={theme}
        toggleTheme={toggleTheme}
      />

      <main>
        {loading ? (
          <h2>Loading products...</h2>
        ) : error ? (
          <h2>Error: {error}</h2>
        ) : (
          <Routes>
            <Route path="/login" element={<Login />} />

            <Route path="/register" element={<Register />} />
            <Route path="/forgot-password" element={<ForgotPassword />} />
            <Route path="/reset-password" element={<ResetPassword />} />
            <Route
              path="/"
              element={
                <Home
                  filteredProducts={currentProducts}
                  categories={categories}
                  selectedCategory={selectedCategory}
                  setSelectedCategory={handleCategoryChange}
                  wishlist={wishlist}
                  addToCart={addToCart}
                  toggleWishlist={toggleWishlist}
                  setSearch={handleSearchChange}
                  currentPage={currentPage}
                  totalPages={totalPages}
                  setCurrentPage={setCurrentPage}
                />
              }
            />

            <Route
              path="/cart"
              element={
                <Cart
                  cart={cart}
                  cartCount={cartCount}
                  cartTotal={cartTotal}
                  //setShowCart={() => navigate("/")}
                  increaseQuantity={increaseQuantity}
                  decreaseQuantity={decreaseQuantity}
                  removeFromCart={removeFromCart}
                  moveToWishlist={moveToWishlist}
                />
              }
            />

            <Route
              path="/wishlist"
              element={
                <Wishlist
                  wishlist={wishlist}
                  addToCart={addToCart}
                  toggleWishlist={toggleWishlist}
                />
              }
            />
            <Route path="/product/:id" element={<ProductDetails />} />
            <Route path="/checkout" element={<Checkout />} />
            <Route path="*" element={<h2>404 - Page Not Found</h2>} />
            <Route path="/payment" element={<Payment />} />
            <Route path="/order-success" element={<OrderSuccess />} />
            <Route path="/orders" element={<OrderHistory />} />
            <Route path="/admin" element={<AdminOrders />} />
          </Routes>
        )}
      </main>

      <Footer />
    </div>
  );
}

export default App;
