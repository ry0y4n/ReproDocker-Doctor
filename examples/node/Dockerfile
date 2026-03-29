FROM node:20-slim

WORKDIR /app

RUN echo '{"name":"test","version":"1.0.0"}' > package.json && \
    echo 'console.log("hello")' > index.js

CMD ["node", "index.js"]
