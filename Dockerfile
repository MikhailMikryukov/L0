# Использование официального образа PostgreSQL
FROM postgres:latest

# Установка пароля для суперпользователя PostgreSQL
ENV POSTGRES_PASSWORD=1337!

# (Опционально) Установка пользователя и базы данных
ENV POSTGRES_USER=postgres
ENV POSTGRES_DB=database