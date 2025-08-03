# Recipes API

Una API REST para gestionar recetas de cocina, construida con Go y Fiber, que incluye autenticación por API key y documentación Swagger.

## 🚀 Características

- ✅ CRUD completo para recetas
- 🔐 Autenticación por API key
- 📚 Documentación automática con Swagger
- 🛡️ Middleware de seguridad
- 🚦 Health check endpoint
- 📝 Validación de datos
- 🎯 Respuestas estructuradas

## 🛠️ Tecnologías

- **Go** 1.21+
- **Fiber v2** - Framework web
- **Swagger/OpenAPI** - Documentación
- **godotenv** - Variables de entorno

## 📦 Instalación

1. Clona el repositorio:
```bash
git clone <repository-url>
cd recipes_api
```

2. Instala las dependencias:
```bash
go mod download
```

3. Copia el archivo de configuración:
```bash
cp .env.example .env
```

4. Configura tu API key en `.env`:
```env
API_KEY=tu-clave-secreta-aqui
```

## 🏃‍♂️ Uso

### Usando Make (Recomendado)

```bash
# Compilar y ejecutar
make run

# Desarrollo con live reload
make dev

# Generar documentación Swagger
make docs

# Ver todos los comandos disponibles
make help
```

### Manualmente

```bash
# Compilar
go build -o bin/server cmd/server/main.go

# Ejecutar
./bin/server
```

## 📖 Documentación API

### Swagger UI
Una vez que el servidor esté ejecutándose, visita:
```
http://localhost:3000/swagger/
```

### Autenticación
Para usar los endpoints protegidos, necesitas proporcionar tu API key:

1. **Query Parameter** (Recomendado para Swagger):
   ```
   ?apikey=tu-clave-secreta
   ```

2. **Header X-API-Key**:
   ```
   X-API-Key: tu-clave-secreta
   ```

3. **Authorization Header**:
   ```
   Authorization: Bearer tu-clave-secreta
   ```

### Endpoints

#### Públicos
- `GET /api/v1/health` - Health check

#### Protegidos (requieren API key)
- `GET /api/v1/recipes` - Obtener todas las recetas
- `GET /api/v1/recipes/{id}` - Obtener receta por ID
- `POST /api/v1/recipes` - Crear nueva receta
- `PUT /api/v1/recipes/{id}` - Actualizar receta
- `DELETE /api/v1/recipes/{id}` - Eliminar receta

## 🧪 Ejemplos de uso

### Health Check
```bash
curl http://localhost:3000/api/v1/health
```

### Crear Receta
```bash
curl -X POST "http://localhost:3000/api/v1/recipes?apikey=tu-clave-secreta" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Pasta Carbonara",
    "description": "Clásico plato de pasta italiana",
    "ingredients": ["pasta", "huevos", "queso", "pancetta"],
    "categories": ["italiana", "pasta", "plato principal"]
  }'
```

### Obtener Recetas
```bash
curl "http://localhost:3000/api/v1/recipes?apikey=tu-clave-secreta"
```

## ⚙️ Configuración

Variables de entorno disponibles:

| Variable | Descripción | Por defecto |
|----------|-------------|-------------|
| `PORT` | Puerto del servidor | `3000` |
| `APP_NAME` | Nombre de la aplicación | `Recipes API` |
| `APP_ENV` | Entorno de la aplicación | `development` |
| `API_KEY` | Clave para autenticación | `default-api-key` |

## 🏗️ Estructura del Proyecto

```
recipes_api/
├── cmd/
│   └── server/
│       └── main.go          # Punto de entrada
├── internal/
│   ├── config/
│   │   └── config.go        # Configuración
│   ├── handlers/
│   │   ├── health.go        # Health check
│   │   └── recipe.go        # Handlers de recetas
│   ├── middleware/
│   │   └── auth.go          # Middleware de autenticación
│   ├── models/
│   │   └── recipe.go        # Modelos de datos
│   └── routes/
│       └── routes.go        # Definición de rutas
├── pkg/
│   └── utils/
│       └── response.go      # Utilidades de respuesta
├── docs/                    # Documentación Swagger generada
├── .env.example            # Ejemplo de configuración
├── Makefile               # Comandos de desarrollo
└── README.md              # Este archivo
```

## 🤝 Contribuir

1. Haz fork del proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## 📄 Licencia

Este proyecto está bajo la Licencia MIT. Ver el archivo `LICENSE` para más detalles.