FROM php:8.2-cli-alpine
WORKDIR /app
RUN apk add --no-cache git unzip libpq-dev
RUN docker-php-ext-install pdo pdo_pgsql
COPY composer.json ./
RUN php -r "copy('https://getcomposer.org/installer', 'composer-setup.php');"  && php composer-setup.php --install-dir=/usr/local/bin --filename=composer  && rm composer-setup.php
RUN composer install --no-dev --prefer-dist
COPY . .
EXPOSE 8080
CMD ["php", "-S", "0.0.0.0:8080", "-t", "public"]
