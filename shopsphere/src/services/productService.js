import api from "./api";

export const getProducts = async () => {
  try {
const response = await api.get("/products?page=1&limit=40");    return response.data.products;
  } catch (error) {
    console.error("Error fetching products:", error);
    throw error;
  }
};
