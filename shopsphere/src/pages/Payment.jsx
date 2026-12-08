import api from "../services/api";
import { useContext, useState } from "react";
import { useNavigate, useLocation } from "react-router-dom";
import { ShopContext } from "../context/ShopContext";
function Payment() {
  const { cart, cartCount, cartTotal, clearCart } = useContext(ShopContext);
  const navigate = useNavigate();
  const location = useLocation();
  const address = location.state?.address;
  const [paymentMethod, setPaymentMethod] = useState("upi");
  const [loading, setLoading] = useState(false);

  async function handlePayment(e) {
    e.preventDefault();

    if (!address) {
      alert("Delivery address is missing. Please enter your address again.");
      navigate("/checkout");
      return;
    }

    if (cart.length === 0) {
      alert("Your cart is empty.");
      navigate("/cart");
      return;
    }
if (paymentMethod === "cod") {
  try {
    setLoading(true);

    const orderResponse = await api.post("/orders", {
              payment_method: "cod",

      items: cart.map((item) => ({
        
        product_id: Number(item.id),
        quantity: Number(item.quantity),
      })),
      address: {
        fullName: address.fullName,
        phone: address.phone,
        house: address.house,
        street: address.street,
        city: address.city,
        state: address.state,
        pinCode: address.pinCode,
        
      },
    });

    const shopOrder = orderResponse.data.order;

    const order = {
      orderId: shopOrder.id,
      items: shopOrder.items,
      totalItems: cartCount,
      totalAmount: shopOrder.total_amount,
      address,
      paymentMethod: "cod",
      orderDate: new Date().toLocaleString("en-IN"),
    };

    clearCart();

    navigate("/order-success", {
      state: { order },
    });
  } catch (error) {
    console.error("COD order failed:", error);

    alert(
      error.response?.data?.error ||
        "Unable to place COD order. Please try again.",
    );
  } finally {
    setLoading(false);
  }

  return;
}
    

    if (!window.Razorpay) {
      alert("Razorpay Checkout could not be loaded. Please refresh the page.");
      return;
    }

    setLoading(true);

    try {
      // 1. Create ShopSphere order
      // 1. Reuse existing pending ShopSphere order if available
      let shopOrder;

      const savedOrderID = sessionStorage.getItem(
        "shopsphere_pending_order_id",
      );

      if (savedOrderID) {
        try {
          const existingResponse = await api.get(`/orders/${savedOrderID}`);

          const existingOrder = existingResponse.data.order;
          const orderItems = existingOrder.items || [];

          const cartMatchesOrder =
            orderItems.length === cart.length &&
            cart.every((cartItem) =>
              orderItems.some(
                (orderItem) =>
                  Number(orderItem.product_id) === Number(cartItem.id) &&
                  Number(orderItem.quantity) === Number(cartItem.quantity),
              ),
            );

         if (
  existingOrder.status === "pending" &&
  (existingOrder.payment_status === "unpaid" ||
    existingOrder.payment_status === "failed") &&
  cartMatchesOrder
) {
            shopOrder = existingOrder;

            console.log("Reusing ShopSphere order:", shopOrder.id);
          } else {
            sessionStorage.removeItem("shopsphere_pending_order_id");
          }
        } catch {
          sessionStorage.removeItem("shopsphere_pending_order_id");
        }
      }

      // Create a new order only when no reusable order exists
      if (!shopOrder) {
  
const orderResponse = await api.post("/orders", {
  payment_method: "online",
  items: cart.map((item) => ({
    product_id: Number(item.id),
    quantity: Number(item.quantity),
  })),
  address: {
    fullName: address.fullName,
    phone: address.phone,
    house: address.house,
    street: address.street,
    city: address.city,
    state: address.state,
    pinCode: address.pinCode,
  },
});

        shopOrder = orderResponse.data.order;
        console.log("Created ShopSphere order:", shopOrder.id);
        sessionStorage.setItem(
          "shopsphere_pending_order_id",
          String(shopOrder.id),
        );
      }

      // 2. Create Razorpay order
      const paymentResponse = await api.post("/payments/create-order", {
        order_id: shopOrder.id,
      });

      const razorpayOrder = paymentResponse.data.order;
      console.log("Razorpay order ID:", razorpayOrder.id);

      // 3. Open Razorpay Checkout
      const options = {
        key: import.meta.env.VITE_RAZORPAY_KEY_ID,
        amount: razorpayOrder.amount,
        currency: razorpayOrder.currency,
        name: "ShopSphere",
        description: `Payment for order ${shopOrder.id}`,
        order_id: razorpayOrder.id,

        handler: async function (paymentResult) {
          console.log("Razorpay Order ID:", paymentResult.razorpay_order_id);
          console.log(
            "Razorpay Payment ID:",
            paymentResult.razorpay_payment_id,
          );
          console.log("Razorpay Signature:", paymentResult.razorpay_signature);
          try {
            // 4. Verify payment through Go backend
            const verifyResponse = await api.post("/payments/verify", {
              razorpay_order_id: paymentResult.razorpay_order_id,
              razorpay_payment_id: paymentResult.razorpay_payment_id,
              razorpay_signature: paymentResult.razorpay_signature,
            });

            const actualPaymentMethod = verifyResponse.data.payment_method;
            console.log("Payment verification response:", verifyResponse.data);
            sessionStorage.removeItem("shopsphere_pending_order_id");
            // 5. Clear cart only after successful verification
            clearCart();

            const order = {
              orderId: shopOrder.id,
              items: shopOrder.items,
              totalItems: cartCount,
              totalAmount: shopOrder.total_amount,
              address,
              paymentMethod: actualPaymentMethod,
              orderDate: new Date().toLocaleString("en-IN"),
            };

            navigate("/order-success", {
              state: { order },
            });
          } catch (error) {
            console.error("Payment verification failed:", error);
            alert(
              error.response?.data?.error ||
                "Payment verification failed. Please contact support before retrying.",
            );
          } finally {
            setLoading(false);
          }
        },

        modal: {
          ondismiss: function () {
            setLoading(false);
            alert("Payment window closed. Your order remains pending.");
          },
        },

        theme: {
          color: "#3399cc",
        },
      };

      const razorpay = new window.Razorpay(options);

      // Handle payment failure
      razorpay.on("payment.failed", function (response) {
        console.error("Payment failed:", response.error);

        setLoading(false);

        alert(
          response.error.description || "Payment failed. Please try again.",
        );
      });

      razorpay.open();
    } catch (error) {
      console.error("Order/payment creation failed:", error);
      alert(
        error.response?.data?.error ||
          "Unable to start payment. Please try again.",
      );
      setLoading(false);
    }
  }

  return (
    <section className="payment-section">
      <div className="payment-header">
        <p className="eyebrow">SECURE CHECKOUT</p>
        <h2>Choose Payment Method</h2>
        <p>Select how you would like to pay for your order.</p>
      </div>

      <div className="payment-container">
        <div className="payment-options">
          <h3>Payment Options</h3>

          <form onSubmit={handlePayment}>
            {/* UPI */}
            <label
              className={`payment-option ${
                paymentMethod === "upi" ? "active" : ""
              }`}
            >
              <input
                type="radio"
                name="payment"
                value="upi"
                checked={paymentMethod === "upi"}
                onChange={(e) => setPaymentMethod(e.target.value)}
              />

              <div className="payment-option-content">
                <span className="payment-icon">📱</span>
                <div>
                  <strong>UPI Payment</strong>
                  <p>Google Pay, PhonePe, Paytm</p>
                </div>
              </div>
            </label>

            {/* {paymentMethod === "upi" && (
              <div className="payment-fields">
                <label>UPI ID</label>
                <input type="text" placeholder="example@upi" required />
              </div>
            )} */}

            {/* Card */}
            <label
              className={`payment-option ${
                paymentMethod === "card" ? "active" : ""
              }`}
            >
              <input
                type="radio"
                name="payment"
                value="card"
                checked={paymentMethod === "card"}
                onChange={(e) => setPaymentMethod(e.target.value)}
              />

              <div className="payment-option-content">
                <span className="payment-icon">💳</span>
                <div>
                  <strong>Credit / Debit Card</strong>
                  <p>Visa, Mastercard and RuPay</p>
                </div>
              </div>
            </label>

            {/* {paymentMethod === "card" && (
              <div className="payment-fields">
                <label>Cardholder Name</label>
                <input type="text" placeholder="Name on card" required />

                <label>Card Number</label>
                <input
                  type="text"
                  placeholder="1234 5678 9012 3456"
                  maxLength={19}
                  required
                />

                <div className="card-extra-fields">
                  <div>
                    <label>Expiry Date</label>
                    <input
                      type="text"
                      placeholder="MM/YY"
                      maxLength={5}
                      required
                    />
                  </div>

                  <div>
                    <label>CVV</label>
                    <input
                      type="password"
                      placeholder="CVV"
                      maxLength={4}
                      required
                    />
                  </div>
                </div>
              </div>
            )} */}

            {/* Cash on Delivery */}
            <label
              className={`payment-option ${
                paymentMethod === "cod" ? "active" : ""
              }`}
            >
              <input
                type="radio"
                name="payment"
                value="cod"
                checked={paymentMethod === "cod"}
                onChange={(e) => setPaymentMethod(e.target.value)}
              />

              <div className="payment-option-content">
                <span className="payment-icon">💵</span>
                <div>
                  <strong>Cash on Delivery</strong>
                  <p>Pay when your order arrives</p>
                </div>
              </div>
            </label>

            {paymentMethod === "cod" && (
              <div className="cod-message">
                You can pay in cash when your order is delivered.
              </div>
            )}

            <button
              type="submit"
              className="place-order-btn"
              disabled={loading}
            >
              {loading
                ? "Processing..."
                : `Place Order · ₹${cartTotal.toLocaleString("en-IN")}`}
            </button>

            <button
              type="button"
              className="back-checkout-btn"
              onClick={() => navigate("/checkout")}
            >
              Back to Checkout
            </button>
          </form>
        </div>

        {/* Order Summary */}
        <div className="payment-summary">
          <h3>Order Summary</h3>

          {cart.map((item) => (
            <div className="checkout-item" key={item.id}>
              <span>
                {item.name} × {item.quantity}
              </span>

              <strong>
                ₹{(item.price * item.quantity).toLocaleString("en-IN")}
              </strong>
            </div>
          ))}

          <hr />

          <div className="checkout-total">
            <span>Total Items</span>
            <strong>{cartCount}</strong>
          </div>

          <div className="checkout-total payment-grand-total">
            <strong>Total Amount</strong>
            <strong>₹{cartTotal.toLocaleString("en-IN")}</strong>
          </div>

          <div className="secure-payment-note">
            🔒 Payments are securely processed through Razorpay.
          </div>
        </div>
      </div>
    </section>
  );
}

export default Payment;
