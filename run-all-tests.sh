echo "Running Backend Tests"
echo "================================"

cd backend
go test ./...
cd ..

echo "================================"
echo "Running frontend test"
echo "================================"

cd frontend
npm test
cd ..

echo "================================"
echo "Running Helm lint"
echo "================================"

helm lint ./k8s/helm

echo "================================"
echo "Rendering Helm Templates"
echo "================================"

helm template app ./k8s/helm > rendered.yaml

echo "================================"
echo "Running kubeconform"
echo "================================"

kubeconform -summary rendered.yaml