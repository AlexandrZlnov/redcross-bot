### ## Получить все блоки меню
curl -X GET http://localhost:8080/admin/blocks \
  -H "Content-Type: application/json"

###
curl -X POST http://localhost:8080/admin/blocks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Главное меню",
    "content": "Добро пожаловать в наше приложение",
    "tags": ["main", "welcome"],
    "isSearchable": true
  }'

curl -X POST http://localhost:8080/admin/blocks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Подменю",
    "content": "Это подменю главного меню",
    "parentId": "123e4567-e89b-12d3-a456-426614174000",
    "tags": ["submenu", "navigation"],
    "isSearchable": true
  }'

curl -X PATCH "http://localhost:8080/admin/blocks?id=123e4567-e89b-12d3-a456-426614174000" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Обновленное главное меню",
    "content": "Обновленное содержимое",
    "tags": ["main", "updated"],
    "isSearchable": false
  }'

curl -X PATCH "http://localhost:8080/admin/blocks?id=123e4567-e89b-12d3-a456-426614174000" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Новый заголовок"
  }'

curl -X PATCH "http://localhost:8080/admin/menu-blocks/search-visibility?id=123e4567-e89b-12d3-a456-426614174000" \
  -H "Content-Type: application/json" \
  -d '{
    "isSearchable": true
  }'
