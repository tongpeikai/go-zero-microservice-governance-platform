# Deployment Notes

The current deployment target is a single local Windows process. Docker Compose for the governance stack is intentionally deferred because Redis, etcd, Prometheus and Grafana images are not authorized for download and Docker VM memory is limited to about 1.9 GiB. PostgreSQL migration SQL is available under `migrations/` for an isolated, explicitly authorized database.
