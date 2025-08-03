# Configuración de API Key en Swagger

## ✅ Métodos de Autenticación Configurados

Tu Swagger ahora está configurado con **3 métodos de autenticación**:

### 1. 🔑 Query Parameter (ApiKeyAuth)
- **Parámetro**: `apikey`
- **Ubicación**: Query string
- **Ejemplo**: `?apikey=tu-clave-secreta`

### 2. 📝 Header X-API-Key (ApiKeyHeader)
- **Header**: `X-API-Key`
- **Valor**: `tu-clave-secreta`

### 3. 🛡️ Authorization Bearer (BearerAuth)
- **Header**: `Authorization`
- **Valor**: `Bearer tu-clave-secreta`

## 🎯 Cómo usar en Swagger UI

### Opción 1: Botón "Authorize" (Recomendado)
1. Abre Swagger: `http://localhost:3000/swagger/`
2. Haz clic en el botón verde **"Authorize"** (🔒) en la parte superior
3. Verás 3 opciones de autenticación:
   - **ApiKeyAuth (query)**: Ingresa tu API key
   - **ApiKeyHeader (apikey)**: Ingresa tu API key
   - **BearerAuth (http, Bearer)**: Ingresa tu API key
4. Llena cualquiera de ellos y haz clic en **"Authorize"**
5. Haz clic en **"Close"**

### Opción 2: Parámetro directo
En cada endpoint protegido, verás un campo **"apikey"** en los parámetros donde puedes ingresar directamente tu API key.

## 🚀 Endpoints Configurados

### Públicos (sin autenticación)
- ✅ `GET /api/v1/health` - Health check

### Protegidos (requieren API key)
- 🔐 `GET /api/v1/recipes` - Obtener todas las recetas
- 🔐 `GET /api/v1/recipes/{id}` - Obtener receta por ID  
- 🔐 `POST /api/v1/recipes` - Crear nueva receta
- 🔐 `PUT /api/v1/recipes/{id}` - Actualizar receta
- 🔐 `DELETE /api/v1/recipes/{id}` - Eliminar receta

## 📋 Ejemplo de Configuración

### .env
```env
API_KEY=mi-clave-super-secreta-2024
```

### Uso en Swagger
1. Valor en Authorize: `mi-clave-super-secreta-2024`
2. O en parámetro apikey: `mi-clave-super-secreta-2024`

## ⚠️ Notas Importantes

- **Cualquier método funciona**: Puedes usar query parameter, header X-API-Key, o Authorization Bearer
- **Swagger muestra ambos**: Tanto el botón Authorize como los parámetros individuales
- **Prioridad**: El middleware busca en este orden:
  1. Query parameter `apikey`
  2. Query parameter `api_key` 
  3. Header `X-API-Key`
  4. Header `Authorization` (Bearer)
  5. Form data `apikey`
  6. Form data `api_key`

¡Tu API ya está completamente configurada con Swagger y múltiples métodos de autenticación! 🎉
