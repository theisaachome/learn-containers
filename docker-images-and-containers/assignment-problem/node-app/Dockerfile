FROM node:slim
LABEL authors="isaac"


WORKDIR /app

COPY package.json /app

RUN npm install

COPY . /app

EXPOSE 3000

CMD ["node","server.js"]