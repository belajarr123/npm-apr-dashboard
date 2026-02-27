#!/bin/bash

# ============================================================================
# OpenSearch Database Performance Testing Script
# ============================================================================
# 
# Usage: ./test_opensearch.sh
# 
# Prerequisites:
# - curl installed
# - jq installed (for pretty JSON output)
# - Access to OpenSearch cluster
#
# ============================================================================

# CONFIGURATION - EDIT THESE VALUES
OPENSEARCH_HOST="https://10.10.10.10:9200"
OPENSEARCH_USER="admin"
OPENSEARCH_PASS="SecurityAppliance#2025!"
INDEX_PATTERN="ndr-zeek-*"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print section header
print_header() {
    echo -e "\n${BLUE}========================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}========================================${NC}\n"
}

# Function to print success
print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

# Function to print error
print_error() {
    echo -e "${RED}✗ $1${NC}"
}

# Function to print warning
print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

# Function to execute query
execute_query() {
    local query="$1"
    local description="$2"
    
    echo -e "${YELLOW}Query:${NC} $description"
    
    response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
        -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
        -H 'Content-Type: application/json' \
        -d "$query" 2>/dev/null)
    
    if command -v jq &> /dev/null; then
        echo "$response" | jq '.'
    else
        echo "$response"
    fi
    
    echo ""
}

# Start testing
echo -e "${GREEN}"
echo "╔════════════════════════════════════════════════════════════╗"
echo "║  OpenSearch Database Performance Testing Script           ║"
echo "╔════════════════════════════════════════════════════════════╗"
echo -e "${NC}"

echo "Configuration:"
echo "  Host: $OPENSEARCH_HOST"
echo "  Index Pattern: $INDEX_PATTERN"
echo ""

# Check if curl is installed
if ! command -v curl &> /dev/null; then
    print_error "curl is not installed. Please install curl first."
    exit 1
fi

# Check if jq is installed (optional but recommended)
if ! command -v jq &> /dev/null; then
    print_warning "jq is not installed. Output will be less readable."
    print_warning "Install jq for better output: apt-get install jq (Debian/Ubuntu) or yum install jq (CentOS/RHEL)"
fi

# Test connection
print_header "TEST 0: Connection Check"
response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/_cluster/health" 2>/dev/null)

if [ $? -eq 0 ]; then
    print_success "Connected to OpenSearch cluster"
    if command -v jq &> /dev/null; then
        cluster_name=$(echo "$response" | jq -r '.cluster_name')
        status=$(echo "$response" | jq -r '.status')
        echo "  Cluster: $cluster_name"
        echo "  Status: $status"
    fi
else
    print_error "Failed to connect to OpenSearch"
    exit 1
fi

# ============================================================================
# TEST 1: Check Total Documents
# ============================================================================
print_header "TEST 1: Total Documents in Index"

query='{
  "size": 0,
  "query": {
    "match_all": {}
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    total=$(echo "$response" | jq -r '.hits.total.value // 0')
    if [ "$total" -gt 0 ]; then
        print_success "Found $total documents in index"
    else
        print_error "No documents found in index $INDEX_PATTERN"
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 2: Sample Document Structure
# ============================================================================
print_header "TEST 2: Sample Document Structure"

query='{
  "size": 1,
  "query": {
    "match_all": {}
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    has_docs=$(echo "$response" | jq -r '.hits.hits | length')
    if [ "$has_docs" -gt 0 ]; then
        print_success "Sample document found"
        echo ""
        echo "Available fields:"
        echo "$response" | jq -r '.hits.hits[0]._source | keys | .[]' | sort | sed 's/^/  - /'
        echo ""
        echo "Full sample document:"
        echo "$response" | jq '.hits.hits[0]._source'
    else
        print_error "No documents to sample"
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 3: Check Database Ports (ECS Format - destination.port)
# ============================================================================
print_header "TEST 3: Database Traffic - destination.port (ECS Format)"

query='{
  "size": 0,
  "query": {
    "bool": {
      "must": [
        {
          "range": {
            "@timestamp": {
              "gte": "now-7d"
            }
          }
        },
        {
          "terms": {
            "destination.port": [3306, 1433, 5432, 27017]
          }
        }
      ]
    }
  },
  "aggs": {
    "ports": {
      "terms": {
        "field": "destination.port",
        "size": 10
      }
    }
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    total=$(echo "$response" | jq -r '.hits.total.value // 0')
    if [ "$total" -gt 0 ]; then
        print_success "Found $total documents with database ports (destination.port)"
        echo ""
        echo "Port distribution:"
        echo "$response" | jq -r '.aggregations.ports.buckets[] | "  - Port \(.key): \(.doc_count) docs (\(
            if .key == 3306 then "MySQL"
            elif .key == 1433 then "SQL Server"
            elif .key == 5432 then "PostgreSQL"
            elif .key == 27017 then "MongoDB"
            else "Unknown"
            end
        ))"'
    else
        print_error "No documents found with destination.port [3306, 1433, 5432, 27017]"
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 4: Check Database Ports (Zeek Format - id.resp_p)
# ============================================================================
print_header "TEST 4: Database Traffic - id.resp_p (Zeek Format)"

query='{
  "size": 0,
  "query": {
    "bool": {
      "must": [
        {
          "range": {
            "@timestamp": {
              "gte": "now-7d"
            }
          }
        },
        {
          "terms": {
            "id.resp_p": [3306, 1433, 5432, 27017]
          }
        }
      ]
    }
  },
  "aggs": {
    "ports": {
      "terms": {
        "field": "id.resp_p",
        "size": 10
      }
    }
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    total=$(echo "$response" | jq -r '.hits.total.value // 0')
    if [ "$total" -gt 0 ]; then
        print_success "Found $total documents with database ports (id.resp_p)"
        echo ""
        echo "Port distribution:"
        echo "$response" | jq -r '.aggregations.ports.buckets[] | "  - Port \(.key): \(.doc_count) docs"'
    else
        print_warning "No documents found with id.resp_p [3306, 1433, 5432, 27017]"
        echo "  This is expected if using ECS format."
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 5: All Available Ports
# ============================================================================
print_header "TEST 5: All Available Ports (Last 7 Days)"

query='{
  "size": 0,
  "query": {
    "range": {
      "@timestamp": {
        "gte": "now-7d"
      }
    }
  },
  "aggs": {
    "all_dest_ports": {
      "terms": {
        "field": "destination.port",
        "size": 50
      }
    }
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    bucket_count=$(echo "$response" | jq -r '.aggregations.all_dest_ports.buckets | length')
    if [ "$bucket_count" -gt 0 ]; then
        print_success "Found $bucket_count unique destination ports"
        echo ""
        echo "Top 20 ports by document count:"
        echo "$response" | jq -r '.aggregations.all_dest_ports.buckets[0:20][] | "  - Port \(.key): \(.doc_count) docs"'
        
        # Check for database ports
        echo ""
        echo "Database ports status:"
        has_3306=$(echo "$response" | jq -r '.aggregations.all_dest_ports.buckets[] | select(.key == 3306) | .doc_count // 0')
        has_1433=$(echo "$response" | jq -r '.aggregations.all_dest_ports.buckets[] | select(.key == 1433) | .doc_count // 0')
        has_5432=$(echo "$response" | jq -r '.aggregations.all_dest_ports.buckets[] | select(.key == 5432) | .doc_count // 0')
        has_27017=$(echo "$response" | jq -r '.aggregations.all_dest_ports.buckets[] | select(.key == 27017) | .doc_count // 0')
        
        [ "$has_3306" -gt 0 ] && print_success "MySQL (3306): $has_3306 docs" || print_warning "MySQL (3306): No traffic"
        [ "$has_1433" -gt 0 ] && print_success "SQL Server (1433): $has_1433 docs" || print_warning "SQL Server (1433): No traffic"
        [ "$has_5432" -gt 0 ] && print_success "PostgreSQL (5432): $has_5432 docs" || print_warning "PostgreSQL (5432): No traffic"
        [ "$has_27017" -gt 0 ] && print_success "MongoDB (27017): $has_27017 docs" || print_warning "MongoDB (27017): No traffic"
    else
        print_error "No destination.port field found in documents"
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 6: Check event.duration Field
# ============================================================================
print_header "TEST 6: Event Duration Field"

query='{
  "size": 0,
  "query": {
    "bool": {
      "must": [
        {
          "exists": {
            "field": "event.duration"
          }
        },
        {
          "range": {
            "@timestamp": {
              "gte": "now-7d"
            }
          }
        }
      ]
    }
  },
  "aggs": {
    "duration_stats": {
      "stats": {
        "field": "event.duration"
      }
    }
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    total=$(echo "$response" | jq -r '.hits.total.value // 0')
    if [ "$total" -gt 0 ]; then
        print_success "Found $total documents with event.duration field"
        echo ""
        echo "Duration statistics (in nanoseconds):"
        echo "$response" | jq '.aggregations.duration_stats'
    else
        print_warning "No documents with event.duration field found"
        echo "  Checking alternative duration fields..."
        
        # Try alternative field
        query2='{
          "size": 1,
          "query": {
            "exists": {
              "field": "duration"
            }
          }
        }'
        
        response2=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
            -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
            -H 'Content-Type: application/json' \
            -d "$query2" 2>/dev/null)
        
        total2=$(echo "$response2" | jq -r '.hits.total.value // 0')
        if [ "$total2" -gt 0 ]; then
            print_success "Found documents with 'duration' field (Zeek format)"
        fi
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 7: Time Range of Data
# ============================================================================
print_header "TEST 7: Data Time Range"

query='{
  "size": 0,
  "aggs": {
    "min_timestamp": {
      "min": {
        "field": "@timestamp"
      }
    },
    "max_timestamp": {
      "max": {
        "field": "@timestamp"
      }
    }
  }
}'

response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
    -X GET "$OPENSEARCH_HOST/$INDEX_PATTERN/_search" \
    -H 'Content-Type: application/json' \
    -d "$query" 2>/dev/null)

if command -v jq &> /dev/null; then
    min_ts=$(echo "$response" | jq -r '.aggregations.min_timestamp.value')
    max_ts=$(echo "$response" | jq -r '.aggregations.max_timestamp.value')
    
    if [ "$min_ts" != "null" ] && [ "$max_ts" != "null" ]; then
        min_date=$(date -d "@$((min_ts/1000))" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || echo "N/A")
        max_date=$(date -d "@$((max_ts/1000))" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || echo "N/A")
        
        print_success "Data time range found"
        echo "  Earliest: $min_date"
        echo "  Latest:   $max_date"
        
        # Calculate hours since last data
        current_ts=$(date +%s)
        latest_ts=$((max_ts/1000))
        hours_diff=$(( (current_ts - latest_ts) / 3600 ))
        
        if [ "$hours_diff" -lt 1 ]; then
            print_success "Data is fresh (less than 1 hour old)"
        elif [ "$hours_diff" -lt 24 ]; then
            print_warning "Data is $hours_diff hours old"
        else
            print_error "Data is $hours_diff hours old (> 24 hours)"
            echo "  Consider checking data ingestion pipeline"
        fi
    else
        print_error "Could not determine time range"
    fi
else
    echo "$response"
fi

# ============================================================================
# TEST 8: Check Alternative Index Patterns
# ============================================================================
print_header "TEST 8: Alternative Index Patterns"

for pattern in "ndr-zeek-*" "ndr-suricata-*" "logs-*" "zeek-*" "filebeat-*"; do
    response=$(curl -sk -u "$OPENSEARCH_USER:$OPENSEARCH_PASS" \
        -X GET "$OPENSEARCH_HOST/$pattern/_search?size=0" \
        -H 'Content-Type: application/json' \
        -d '{"query":{"match_all":{}}}' 2>/dev/null)
    
    if command -v jq &> /dev/null; then
        total=$(echo "$response" | jq -r '.hits.total.value // 0' 2>/dev/null)
        if [ "$total" -gt 0 ]; then
            print_success "$pattern: $total documents"
        else
            echo "  $pattern: No data"
        fi
    fi
done

# ============================================================================
# SUMMARY AND RECOMMENDATIONS
# ============================================================================
print_header "SUMMARY & RECOMMENDATIONS"

echo "Based on the test results above, here are the recommendations:"
echo ""
echo "1. Check TEST 1: If total documents = 0"
echo "   → Verify index pattern name"
echo "   → Check data ingestion pipeline"
echo ""
echo "2. Check TEST 2: Review sample document fields"
echo "   → Verify field names match your code"
echo "   → Note if using ECS format or Zeek format"
echo ""
echo "3. Check TEST 3 & TEST 4: Database port traffic"
echo "   → If TEST 3 has data: Use ECS format (destination.port)"
echo "   → If TEST 4 has data: Use Zeek format (id.resp_p)"
echo "   → If both empty: Check TEST 5 for actual ports in use"
echo ""
echo "4. Check TEST 5: Available ports"
echo "   → If database ports missing: Database traffic not captured"
echo "   → If ports are different: Update code with correct ports"
echo ""
echo "5. Check TEST 6: Duration field"
echo "   → Verify duration field exists and in correct unit"
echo "   → event.duration is in nanoseconds (ECS)"
echo "   → duration is in seconds (Zeek)"
echo ""
echo "6. Check TEST 7: Data freshness"
echo "   → If data is old: Fix ingestion pipeline"
echo "   → If data is fresh: Adjust time range in code"
echo ""
echo "7. Check TEST 8: Alternative indices"
echo "   → If data exists in different index: Update INDEX_PATTERN"
echo ""

print_header "END OF TESTING"

echo ""
echo "Save this output and share with your team for troubleshooting!"
echo ""