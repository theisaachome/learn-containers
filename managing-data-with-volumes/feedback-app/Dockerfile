FROM node:slim
LABEL authors="isaac"

WORKDIR /app

COPY package.json /app
RUN npm install


COPY . .
ENV PORT 80

EXPOSE $PORT

# path inside of the container
#VOLUME ["/app/feedback"]
#docker run -d -p 3000:80 --rm --name feedback-app -v feedback:/app/feedback feedback-app:volumes
CMD ["npm","start"]

# docker volume binding
#docker run -d -p 3000:80 --name feedback-app -v feedback:/app/feedback -v $(pwd):/app -v /app/node_modules  feedback-app:volumes