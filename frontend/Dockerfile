FROM node:20-alpine

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies including web support
RUN npm install && \
    npx expo install react-dom react-native-web

# Copy application code
COPY . .

EXPOSE 8081 19006

# Use webpack dev server which properly binds to 0.0.0.0
CMD ["npx", "expo", "start", "--web", "--port", "19006"]
