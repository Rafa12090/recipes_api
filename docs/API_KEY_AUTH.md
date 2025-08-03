# API Key Authentication Middleware

Este middleware requiere una API key válida para acceder a las rutas protegidas.

## Configuración

Agrega tu API key en el archivo `.env`:

```env
API_KEY=tu-api-key-secura
```

## Uso

El middleware acepta la API key de múltiples formas:

### 1. Query Parameter
```
GET /api/v1/recipes?apikey=tu-api-key
GET /api/v1/recipes?api_key=tu-api-key
```

### 2. Header X-API-Key
```
X-API-Key: tu-api-key
```

### 3. Authorization Header
```
Authorization: Bearer tu-api-key
```

### 4. Form Data
```
apikey=tu-api-key
api_key=tu-api-key
```

## Rutas Protegidas

- `GET /api/v1/recipes` - Obtener todas las recetas
- `GET /api/v1/recipes/:id` - Obtener receta por ID
- `POST /api/v1/recipes` - Crear nueva receta
- `PUT /api/v1/recipes/:id` - Actualizar receta
- `DELETE /api/v1/recipes/:id` - Eliminar receta

## Rutas Públicas

- `GET /api/v1/health` - Health check (no requiere API key)

## Respuestas de Error

Sin API key:
```json
{
  "success": false,
  "message": "API key is required"
}
```

API key inválida:
```json
{
  "success": false,
  "message": "Invalid API key"
}
```
