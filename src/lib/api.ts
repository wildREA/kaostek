export async function getProducts() {
    const res = await fetch("http://localhost:8080/products");
    if (!res.ok) throw new Error("API died :(");
    return res.json();
}
