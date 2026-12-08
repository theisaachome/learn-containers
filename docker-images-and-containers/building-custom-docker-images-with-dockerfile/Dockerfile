FROM node:slim
LABEL authors="isaac"
# Create working directory
WORKDIR /app

COPY package.json /app
# First dot refer to the current directory and sub-directories  (out out of directory)
# Second path (/app) directory refer to Inside docker directories


# run npm install
RUN npm install

COPY . /app

# Need to Expose the port
EXPOSE 80


# Start the application CMD with array
CMD ["node", "server.js"]

