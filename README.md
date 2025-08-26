# GO-CalculatorApp

Сервис для выполнения вычислений с использованием **Go** и базы данных **PostgreSQL**

## Запуск проекта

1. Установить фронтенд - https://github.com/EvgenyMentor/CalculatorAppFrontendPantela
2. Скопируйте `.env.example` в `.env` и заполните переменные:
   ```bash
   PG_USER=your_user
   PG_PASSWORD=your_password
   PG_DATABASE=your_database
    ```
3. Дать права на исполнение для `run.sh`:
    ```bash
   chmod +x run.sh
    ```
4. Запустить скрипт run.sh:
    ```bash
   ./run.sh
    ```