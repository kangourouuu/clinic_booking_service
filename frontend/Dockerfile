FROM node:20-alpine
RUN addgroup -S -g 10001 appgroup && adduser -S -u 10001 -G appgroup appuser
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN chown -R 10001:10001 /app
USER 10001
EXPOSE 3000
CMD ["npm", "run", "dev"]
