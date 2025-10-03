const express = require("express");
const app = express();
const PORT = 3001;
// Endpoint simple de usuarios
app.get("/usuarios", (req, res) => {
res.json([
{ id: 1, nombre: "Ana" },
{ id: 2, nombre: "Luis" }
]);
});
// IMPORTANTE: escuchar en 0.0.0.0 para que funcione dentro del contenedor
// Con esto mi contenedor recibe solicitudes externas, escuhar peticiones
app.listen(PORT, "0.0.0.0", () => {
console.log(`Servicio de Usuarios corriendo en puerto ${PORT}`); });