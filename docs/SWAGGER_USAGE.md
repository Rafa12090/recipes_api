# Swagger Documentation

La documentación de Swagger está disponible en: `http://localhost:3000/swagger/`

## Configuración de API Key

Para usar las rutas protegidas en Swagger:

1. Abre la documentación de Swagger: `http://localhost:3000/swagger/`
2. Haz clic en el botón "Authorize" en la parte superior derecha
3. Ingresa tu API key en el campo `apikey`
4. Haz clic en "Authorize"

## Métodos de autenticación soportados en Swagger

### 1. Query Parameter (Recomendado para Swagger)
- Parámetro: `apikey` o `api_key`
- Ejemplo: `?apikey=tu-api-key`

### 2. Headers
- `X-API-Key: tu-api-key`
- `Authorization: Bearer tu-api-key`

### 3. Form Data
- `apikey=tu-api-key`
- `api_key=tu-api-key`

## Endpoints disponibles

### Públicos (sin API key)
- `GET /api/v1/health` - Health check

### Protegidos (requieren API key)
- `GET /api/v1/recipes` - Obtener todas las recetas
- `GET /api/v1/recipes/{id}` - Obtener receta por ID
- `POST /api/v1/recipes` - Crear nueva receta
- `PUT /api/v1/recipes/{id}` - Actualizar receta
- `DELETE /api/v1/recipes/{id}` - Eliminar receta

## Ejemplo de uso con curl

```bash
# Health check (público)
curl "http://localhost:3000/api/v1/health"

# Obtener recetas (protegido)
curl "http://localhost:3000/api/v1/recipes?apikey=tu-api-key"

# Crear receta (protegido)
curl -X POST "http://localhost:3000/api/v1/recipes?apikey=tu-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Pasta Carbonara",
    "description": "Classic Italian pasta dish",
    "ingredients": ["pasta", "eggs", "cheese", "pancetta"],
    "categories": ["italian", "pasta", "main course"]
  }'
```
