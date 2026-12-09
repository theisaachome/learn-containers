## ARGments & ENVironment variables


Docker supports build-time ARGuments and runtime ENVironment variables.
- ARGuments are used during build-time
   - Available inside of Dockerfile, NOT accessible in CMD or any application code.
   - Set on Image build (docker build) via --build-arg
- ENVironment variables are used during runtime
  - Available inside of Dockerfile & in application code.
  - Set via ENV in Dockerfile or via --env on docker run

# Build
docker build -t env-demo .

# Run with environment variables
docker run -p 8080:8080 -e APP_ENV=production -e DB_HOST=localhost env-demo

# Run with command-line arguments
docker run -p 8080:8080 env-demo ./server --debug --verbose