# modules/api-dashboard/main.tf, in a module that the environments' root modules call.
# This file holds all of the module's resources.

resource "google_monitoring_dashboard" "main" {
  project        = var.project_id
  dashboard_json = <<-JSON
    {
      "displayName": "API",
      "mosaicLayout": {
        "columns": 12,
        "tiles": [
          {
            "width": 6,
            "height": 4,
            "widget": {
              "title": "Requests",
              "xyChart": {
                "dataSets": [
                  {
                    "timeSeriesQuery": {
                      "timeSeriesFilter": {
                        "filter": "metric.type=\"run.googleapis.com/request_count\"",
                        "aggregation": {
                          "alignmentPeriod": "60s",
                          "perSeriesAligner": "ALIGN_RATE"
                        }
                      }
                    }
                  }
                ]
              }
            }
          },
          {
            "xPos": 6,
            "width": 6,
            "height": 4,
            "widget": {
              "title": "Latency",
              "xyChart": {
                "dataSets": [
                  {
                    "timeSeriesQuery": {
                      "timeSeriesFilter": {
                        "filter": "metric.type=\"run.googleapis.com/request_latencies\"",
                        "aggregation": {
                          "alignmentPeriod": "60s",
                          "perSeriesAligner": "ALIGN_PERCENTILE_99"
                        }
                      }
                    }
                  }
                ]
              }
            }
          }
        ]
      }
    }
  JSON
}
