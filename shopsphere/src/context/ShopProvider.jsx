
import { getProducts } from "../services/productService";
import { useState, useEffect } from "react";
import { ShopContext } from "./ShopContext";
import { useAuth } from "./AuthContext";

function ShopProvider({ children }) {
  const { user, isAuthenticated } = useAuth();

  const userKey =
    isAuthenticated && user?.id ? String(user.id) : "guest";

  const [loadedUserKey, setLoadedUserKey] = useState(null);

  const [products, setProducts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const [cart, setCart] = useState([]);
  const [wishlist, setWishlist] = useState([]);

  // Fetch products
  useEffect(() => {
    async function fetchProducts() {
      try {
        setLoading(true);
        const data = await getProducts();
        setProducts(data);
      } catch (error) {
        setError(error.message);
      } finally {
        setLoading(false);
      }
    }

    fetchProducts();
  }, []);

  // Load the correct customer's cart and wishlist
  useEffect(() => {
    try {
      const savedCart = localStorage.getItem(
        `shopsphere-cart-${userKey}`
      );

      const savedWishlist = localStorage.getItem(
        `shopsphere-wishlist-${userKey}`
      );

      setCart(savedCart ? JSON.parse(savedCart) : []);
      setWishlist(
        savedWishlist ? JSON.parse(savedWishlist) : []
      );

      setLoadedUserKey(userKey);
    } catch (error) {
      console.error("Unable to load shopping data:", error);

      setCart([]);
      setWishlist([]);
      setLoadedUserKey(userKey);
    }
  }, [userKey]);

  // Save cart only after the correct user's data is loaded
  useEffect(() => {
    if (loadedUserKey !== userKey) return;

    localStorage.setItem(
      `shopsphere-cart-${userKey}`,
      JSON.stringify(cart)
    );
  }, [cart, userKey, loadedUserKey]);

  // Save wishlist only after the correct user's data is loaded
  useEffect(() => {
    if (loadedUserKey !== userKey) return;

    localStorage.setItem(
      `shopsphere-wishlist-${userKey}`,
      JSON.stringify(wishlist)
    );
  }, [wishlist, userKey, loadedUserKey]);

  // Clear cart
  function clearCart() {
    setCart([]);
  }

  // Add product to cart
  function addToCart(product) {
    setCart((currentCart) => {
      const existingProduct = currentCart.find(
        (item) => item.id === product.id
      );

      if (existingProduct) {
        return currentCart.map((item) =>
          item.id === product.id
            ? { ...item, quantity: item.quantity + 1 }
            : item
        );
      }

      return [...currentCart, { ...product, quantity: 1 }];
    });
  }

  // Increase quantity
  function increaseQuantity(id) {
    setCart((currentCart) =>
      currentCart.map((item) =>
        item.id === id
          ? { ...item, quantity: item.quantity + 1 }
          : item
      )
    );
  }

  // Decrease quantity
  function decreaseQuantity(id) {
    setCart((currentCart) =>
      currentCart
        .map((item) =>
          item.id === id
            ? { ...item, quantity: item.quantity - 1 }
            : item
        )
        .filter((item) => item.quantity > 0)
    );
  }

  // Remove product from cart
  function removeFromCart(id) {
    setCart((currentCart) =>
      currentCart.filter((item) => item.id !== id)
    );
  }

  // Add or remove product from wishlist
  function toggleWishlist(product) {
    setWishlist((currentWishlist) => {
      const exists = currentWishlist.some(
        (item) => item.id === product.id
      );

      return exists
        ? currentWishlist.filter(
            (item) => item.id !== product.id
          )
        : [...currentWishlist, product];
    });
  }

  // Move product from cart to wishlist
  function moveToWishlist(product) {
    setWishlist((currentWishlist) => {
      const exists = currentWishlist.some(
        (item) => item.id === product.id
      );

      return exists
        ? currentWishlist
        : [...currentWishlist, product];
    });

    removeFromCart(product.id);
  }

  return (
    <ShopContext.Provider
      value={{
        cart,
        wishlist,
        addToCart,
        increaseQuantity,
        decreaseQuantity,
        removeFromCart,
        toggleWishlist,
        moveToWishlist,
        clearCart,

        cartCount: cart.reduce(
          (total, item) => total + item.quantity,
          0
        ),

        cartTotal: cart.reduce(
          (total, item) =>
            total + item.price * item.quantity,
          0
        ),

        products,
        loading,
        error,
      }}
    >
      {children}
    </ShopContext.Provider>
  );
}

export default ShopProvider;
