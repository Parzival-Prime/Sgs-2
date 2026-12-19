
### Added

- Add the geoip2 filter ([#2147](https://github.com/fluent/fluent-operator/pull/2147))
- Add the kafka input ([#2143](https://github.com/fluent/fluent-operator/pull/2143))
- Add the prometheus_remote_write input ([#2145](https://github.com/fluent/fluent-operator/pull/2145))
- Add the type_converter filter ([#2132](https://github.com/fluent/fluent-operator/pull/2132))
- Add the prometheus, prometheus_monitor and prometheus_output_monitor inputs ([#2128](https://github.com/fluent/fluent-operator/pull/2128))
- Let a catch-all filter keep its place in the filter order ([#2125](https://github.com/fluent/fluent-operator/pull/2125))
- Let a ClusterFilter run after the namespaced Filters ([#2121](https://github.com/fluent/fluent-operator/pull/2121))
- Add the sysinfo filter ([#2134](https://github.com/fluent/fluent-operator/pull/2134))
- Add totalLimitSize to the forward output ([#2127](https://github.com/fluent/fluent-operator/pull/2127))
- Add serviceAccountName to run Fluent Bit as an existing ServiceAccount ([#2120](https://github.com/fluent/fluent-operator/pull/2120))
- Let a ClusterFilter name the namespace of its Lua script ConfigMap ([#2108](https://github.com/fluent/fluent-operator/pull/2108))
- Add keyNotExists to the modify filter conditions ([#2111](https://github.com/fluent/fluent-operator/pull/2111))
- Add the mkdir option to the file output ([#2097](https://github.com/fluent/fluent-operator/pull/2097))
- Add the azure_logs_ingestion output ([#2107](https://github.com/fluent/fluent-operator/pull/2107))
- Read Kafka output rdkafka properties from secrets ([#2096](https://github.com/fluent/fluent-operator/pull/2096))
- Add ports to expose inputs the operator can't derive ports for ([#2090](https://github.com/fluent/fluent-operator/pull/2090))
- Make the namespace routing rewrite_tag key configurable ([#2088](https://github.com/fluent/fluent-operator/pull/2088))
- Support a PodDisruptionBudget for the Fluentd StatefulSet ([#2085](https://github.com/fluent/fluent-operator/pull/2085))
- Add flush interval options to the log_to_metrics filter ([#2084](https://github.com/fluent/fluent-operator/pull/2084))
- Add compress option to the forward output ([#2083](https://github.com/fluent/fluent-operator/pull/2083))

### Fixed

- Render structuredMetadataKeys of the Loki output as structured_metadata_map_keys ([#2150](https://github.com/fluent/fluent-operator/pull/2150))
- Set spec.annotations on the StatefulSet and DaemonSet too ([#2119](https://github.com/fluent/fluent-operator/pull/2119))
- Honor buffer.enable in the Fluentd outputs ([#2118](https://github.com/fluent/fluent-operator/pull/2118))
- Use the buffer scope in the Fluentd OpenSearch output ([#2115](https://github.com/fluent/fluent-operator/pull/2115))
- Honor logstashFormat: false in the Fluentd ES and OpenSearch outputs ([#2114](https://github.com/fluent/fluent-operator/pull/2114))
- Honor logstashFormat: false in the Elasticsearch ClusterOutput ([#2113](https://github.com/fluent/fluent-operator/pull/2113))
- Set the pod annotations on the DaemonSet too ([#2112](https://github.com/fluent/fluent-operator/pull/2112))
- Give each instance its own ClusterRole so rbacRules aren't overwritten ([#2094](https://github.com/fluent/fluent-operator/pull/2094))

### Changed

- The operator now creates one ClusterRole per FluentBit, Collector and Fluentd instance instead of one shared ClusterRole per component. The operator ClusterRole gains `delete` on `clusterrolebindings` and access to `poddisruptionbudgets`. Rules added by hand to the old shared ClusterRoles no longer apply; move them to `spec.rbacRules`. See the [v3.12.0 upgrade notes](https://github.com/fluent/fluent-operator/releases/tag/v3.12.0) ([#2094](https://github.com/fluent/fluent-operator/pull/2094))
- `fluentbit.output.loki.httpUser` and `httpPassword` no longer default to `myuser`/`mypass`; set them explicitly if you relied on the defaults ([#2091](https://github.com/fluent/fluent-operator/pull/2091))
- Bumped default Fluent Bit image tag to `5.2.1` ([#2124](https://github.com/fluent/fluent-operator/pull/2124))
- Bumped fluent-operator to v3.12.0
