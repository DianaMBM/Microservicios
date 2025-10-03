from flask import Flask, jsonify
import requests

app = Flask(__name__)

@app.route('/pedidos')
def get_pedidos():
    try:
        # Obtener usuarios (desde el microservicio de usuarios)
        usuarios = requests.get("http://usuarios:3001/usuarios", timeout=3).json()
        
        # Obtener inventario (desde el microservicio de inventarios)
        inventario = requests.get("http://inventarios:3003/inventarios", timeout=3).json()

        cliente = usuarios[0]["nombre"]
        producto = inventario[0]["producto"]
        stock = inventario[0]["cantidad"]

        return jsonify({
            "pedidoId": 101,
            "cliente": cliente,
            "producto": producto,
            "stockDisponible": stock
        })

    except requests.exceptions.RequestException as e:
        return jsonify({"error": "Error al contactar microservicios", "detalle": str(e)}), 500


if __name__ == '__main__':
    app.run(host='0.0.0.0', port=3002)
