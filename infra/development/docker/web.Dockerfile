ARG NODE_VERSION=26.2.0

FROM node:${NODE_VERSION} AS deps

WORKDIR /app

COPY web/package*.json ./

RUN npm install

COPY web ./

RUN chown -R node:node /app

USER node

EXPOSE 5173

ENTRYPOINT [ "npm", "run", "dev", "--", "--host", "0.0.0.0" ]
