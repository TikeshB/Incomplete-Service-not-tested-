# Distributed Caching Strategy with Redis Clusters

## Overview

This document outlines the distributed caching strategy using Redis clusters for our Instagram-level application architecture designed to handle billions of users. Effective caching is critical for maintaining performance, reducing database load, and ensuring responsiveness at extreme scale.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Application Layer                            │
│                                                                     │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │
│  │User Service │  │Content Svc  │  │Interaction  │  │Other Services│  │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘  │
│         │               │               │               │         │
└─────────┼───────────────┼───────────────┼───────────────┼─────────┘
          │               │               │               │
          ▼               ▼               ▼               ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        Cache Access Layer                           │
│                                                                     │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │
│  │Cache Router │  │Serialization│  │Consistency  │  │Cache Policy │  │
│  └──────┬──────┘  └─────────────┘  │  Manager    │  │  Manager    │  │
│         │                          └─────────────┘  └─────────────┘  │
└─────────┼──────────────────────────────────────────────────────────┘
          │
┌─────────┼──────────────────────────────────────────────────────────┐
│         │           Redis Cluster Layer                             │
│         │                                                           │
│         ▼                                                           │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                     Cluster Directory                       │    │
│  └─────────────────────────────────────────────────────────────┘    │
│         │               │               │               │           │
│         ▼               ▼               ▼               ▼           │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  │
│  │Redis Cluster│  │Redis Cluster│  │Redis Cluster│  │Redis Cluster│  │
│  │  Region 1   │  │  Region 2   │  │  Region 3   │  │  Region N   │  │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘  │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

## Key Concepts

### 1. Multi-Level Caching

Implementing multiple layers of caching to optimize for different access patterns and latency requirements.

#### Levels

- **L1: Application Memory Cache**
  - In-process memory cache (e.g., Caffeine, Guava)
  - Very low latency (<1ms)
  - Limited by application instance memory
  - Typically 1-5 seconds TTL

- **L2: Distributed Cache (Redis)**
  - Shared across service instances
  - Low latency (1-5ms)
  - Larger capacity than L1
  - Typically 30 seconds to 1 hour TTL

- **L3: Regional Distributed Cache**
  - Shared across services in a region
  - Medium latency (5-20ms)
  - Very large capacity
  - Typically 1 hour to 1 day TTL

- **L4: Global Distributed Cache**
  - Shared across all regions
  - Higher latency (20-100ms)
  - Enormous capacity
  - Typically 1 day to 1 week TTL

### 2. Redis Cluster Architecture

#### Cluster Components

- **Master Nodes**: Handle read and write operations
- **Replica Nodes**: Handle read operations, provide failover
- **Shards**: Data partitioned across shards using hash slots
- **Sentinel**: Monitors nodes and handles failover
- **Cluster Manager**: Manages cluster configuration and scaling

#### Cluster Topology

- **Regional Clusters**: Independent clusters in each region
- **Cross-Region Replication**: Asynchronous replication between regions
- **Shard Distribution**: Even distribution of hash slots across nodes
- **Replica Distribution**: Replicas distributed across availability zones

### 3. Cache Data Models

#### Key Design

- **Namespace Prefixing**: `{service}:{entity}:{id}:{attribute}`
- **Composite Keys**: For related data `{service}:{entity}:{id}:{related_entity}:{related_id}`
- **Collection Keys**: For lists `{service}:{entity}:{id}:{collection_name}`
- **Versioned Keys**: For cache invalidation `{service}:{entity}:{id}:{version}`

#### Value Serialization

- **JSON**: For structured data with flexibility
- **Protocol Buffers**: For efficient binary serialization
- **MessagePack**: For compact binary serialization
- **Custom Formats**: For specialized data types

### 4. Cache Patterns

#### Read Patterns

- **Cache-Aside (Lazy Loading)**
  - Check cache first, if miss, read from database and update cache
  - Good for read-heavy workloads with moderate write frequency
  - Implemented at the application level

- **Read-Through**
  - Application reads only from cache
  - Cache is responsible for loading from database on miss
  - Simplifies application code
  - Requires cache provider with read-through capability

#### Write Patterns

- **Write-Around**
  - Write directly to database, bypass cache
  - Cache entries loaded on demand (cache miss)
  - Good for write-heavy workloads where reads are delayed

- **Write-Through**
  - Write to cache and database in same operation
  - Ensures cache is always up-to-date
  - Higher write latency
  - Good for read-heavy workloads with immediate consistency needs

- **Write-Back (Write-Behind)**
  - Write only to cache
  - Cache asynchronously writes to database
  - Lowest write latency
  - Risk of data loss if cache fails before flush
  - Good for high-frequency updates to same data

### 5. Cache Invalidation Strategies

#### Time-Based Invalidation

- **TTL (Time-To-Live)**: Automatic expiration after set time
- **Sliding TTL**: Reset expiration on access
- **Variable TTL**: Different expiration times based on data type
- **Hierarchical TTL**: Related data with coordinated expiration

#### Event-Based Invalidation

- **Direct Invalidation**: Explicitly delete cache entries on update
- **Publish-Subscribe**: Broadcast invalidation events to all services
- **Version Invalidation**: Increment version on update, use versioned keys
- **Batch Invalidation**: Group invalidations for efficiency

## Domain-Specific Caching Strategies

### 1. User Data Caching

#### Cache Structure

- **User Profile**: `user:profile:{user_id}`
  - TTL: 1 hour
  - Invalidation: On profile update
  - Storage: Hash or JSON

- **User Authentication**: `user:auth:{user_id}`
  - TTL: 15 minutes
  - Invalidation: On password change or logout
  - Storage: Hash with sensitive data encrypted

- **User Settings**: `user:settings:{user_id}`
  - TTL: 1 hour
  - Invalidation: On settings update
  - Storage: Hash or JSON

- **User Social Graph**: `user:graph:{user_id}:{relation_type}`
  - TTL: 30 minutes
  - Invalidation: On follow/unfollow events
  - Storage: Sorted sets for efficient operations

#### Implementation

- **Read Pattern**: Cache-aside for profiles, read-through for auth
- **Write Pattern**: Write-through for auth, write-around for profiles
- **Consistency**: Strong consistency for auth, eventual for profiles
- **Scaling Strategy**: Shard by user_id

### 2. Content Data Caching

#### Cache Structure

- **Content Metadata**: `content:meta:{content_id}`
  - TTL: 1 day
  - Invalidation: On metadata update
  - Storage: Hash or JSON

- **Content Thumbnails**: `content:thumb:{content_id}:{size}`
  - TTL: 1 week
  - Invalidation: On thumbnail update
  - Storage: Binary data with compression

- **Content Lists**: `content:list:{list_type}:{page}`
  - TTL: 5 minutes for trending, 1 hour for others
  - Invalidation: On list update or scheduled refresh
  - Storage: Sorted sets or JSON arrays

- **User Content Feed**: `content:feed:{user_id}:{feed_type}:{page}`
  - TTL: 5 minutes
  - Invalidation: On feed refresh or content update
  - Storage: Sorted sets with score as timestamp

#### Implementation

- **Read Pattern**: Cache-aside for metadata, read-through for feeds
- **Write Pattern**: Write-around for content, write-through for feeds
- **Consistency**: Eventual consistency with version tracking
- **Scaling Strategy**: Shard by content_id for content, user_id for feeds

### 3. Interaction Data Caching

#### Cache Structure

- **Interaction Counts**: `interaction:count:{content_id}:{type}`
  - TTL: 10 minutes
  - Invalidation: Periodic refresh from database
  - Storage: Counters or hash

- **User Interactions**: `interaction:user:{user_id}:{content_id}`
  - TTL: 1 day
  - Invalidation: On interaction change
  - Storage: Sets or hash

- **Recent Interactions**: `interaction:recent:{content_id}:{type}:{page}`
  - TTL: 5 minutes
  - Invalidation: On new interactions
  - Storage: Sorted sets with score as timestamp

#### Implementation

- **Read Pattern**: Cache-aside with background refresh
- **Write Pattern**: Write-through with counter increment
- **Consistency**: Eventual consistency with periodic reconciliation
- **Scaling Strategy**: Shard by content_id

### 4. Search and Discovery Caching

#### Cache Structure

- **Search Results**: `search:results:{query_hash}:{page}`
  - TTL: 5 minutes
  - Invalidation: Time-based only
  - Storage: Sorted sets or JSON arrays

- **Trending Topics**: `discovery:trending:{category}:{region}`
  - TTL: 5 minutes
  - Invalidation: Scheduled refresh
  - Storage: Sorted sets with score as trend weight

- **Recommendations**: `discovery:rec:{user_id}:{rec_type}:{page}`
  - TTL: 30 minutes
  - Invalidation: Scheduled refresh or on significant user action
  - Storage: Sorted sets or JSON arrays

#### Implementation

- **Read Pattern**: Cache-aside with background refresh
- **Write Pattern**: Periodic batch updates
- **Consistency**: Loose consistency with focus on freshness
- **Scaling Strategy**: Shard by query characteristics or user_id

## Redis Cluster Implementation

### 1. Cluster Configuration

#### Sizing Guidelines

- **Memory**: 25-30% headroom above working set
- **Nodes**: Minimum 3 master nodes per cluster
- **Replicas**: Minimum 1 replica per master
- **Shards**: Start with 3-6 shards, scale based on data size and throughput
- **Connections**: Monitor and adjust max connections based on usage

#### Configuration Parameters

- **maxmemory-policy**: `volatile-lru` for TTL-based eviction
- **cluster-node-timeout**: 5000ms (adjust based on network stability)
- **cluster-replica-validity-factor**: 10 (prevent unnecessary failovers)
- **cluster-migration-barrier**: 1 (minimum replicas before migration)
- **cluster-require-full-coverage**: no (continue operation with partial failures)

### 2. Regional Deployment

#### Multi-Region Strategy

- **Primary Region**: Main cluster for writes
- **Secondary Regions**: Read replicas with local caching
- **Cross-Region Replication**: Asynchronous with Redis Enterprise or custom solution
- **Region Failover**: Automated failover with manual promotion for cross-region

#### Latency Optimization

- **Local Reads**: Route reads to local region
- **Sticky Writes**: Route writes to primary region
- **Latency-Based Routing**: Route to lowest latency region when possible
- **Regional Affinity**: Cache user data in their primary region

### 3. Scaling Strategy

#### Horizontal Scaling

- **Add Shards**: When memory usage exceeds 70% or CPU exceeds 60%
- **Rebalance**: Automatically redistribute hash slots
- **Pre-Splitting**: Pre-allocate hash slots for future growth
- **Gradual Scaling**: Add one shard at a time to minimize disruption

#### Vertical Scaling

- **Instance Sizing**: Start with medium instances, scale up as needed
- **Memory Optimization**: Use appropriate data structures and compression
- **Connection Pooling**: Optimize client connections
- **Pipelining**: Batch operations for efficiency

### 4. High Availability

#### Failover Configuration

- **Automatic Failover**: Enabled with appropriate timeouts
- **Quorum Settings**: Majority of master nodes required for failover
- **Split Brain Prevention**: Proper network configuration and timeouts
- **Failure Detection**: Multiple failure detection mechanisms

#### Disaster Recovery

- **Regular Backups**: RDB snapshots on schedule
- **Backup Storage**: Durable storage with encryption
- **Recovery Testing**: Regular testing of recovery procedures
- **Cross-Region Recovery**: Procedures for region-wide failures

## Client-Side Implementation

### 1. Client Libraries

#### Recommended Libraries

- **Go**: `go-redis/redis` with cluster support
- **Java**: Lettuce or Redisson
- **Node.js**: ioredis
- **Python**: redis-py with cluster support
- **Ruby**: redis-rb with redis-cluster

#### Client Configuration

- **Connection Pooling**: Appropriate pool size based on service needs
- **Timeout Settings**: Connect, read, write timeouts
- **Retry Policy**: Exponential backoff with jitter
- **Circuit Breaker**: Prevent cascading failures

### 2. Caching Middleware

#### Components

- **Cache Manager**: Central configuration and management
- **Cache Client**: Abstraction over Redis client
- **Cache Serializer**: Handle data serialization/deserialization
- **Cache Metrics**: Collect and report cache performance metrics

#### Implementation

```go
// Example Go implementation of cache middleware
type CacheManager struct {
    client      redis.ClusterClient
    serializer  Serializer
    metrics     MetricsCollector
    config      CacheConfig
}

func (cm *CacheManager) Get(ctx context.Context, key string, value interface{}) error {
    // Add tracing
    span, ctx := tracer.StartSpanFromContext(ctx, "cache.get")
    defer span.Finish()
    
    // Get from cache
    data, err := cm.client.Get(ctx, key).Bytes()
    if err != nil {
        if err == redis.Nil {
            cm.metrics.IncMiss(key)
            return ErrCacheMiss
        }
        cm.metrics.IncError(key)
        return err
    }
    
    // Deserialize
    err = cm.serializer.Unmarshal(data, value)
    if err != nil {
        cm.metrics.IncError(key)
        return err
    }
    
    cm.metrics.IncHit(key)
    return nil
}

func (cm *CacheManager) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    // Add tracing
    span, ctx := tracer.StartSpanFromContext(ctx, "cache.set")
    defer span.Finish()
    
    // Serialize
    data, err := cm.serializer.Marshal(value)
    if err != nil {
        cm.metrics.IncError(key)
        return err
    }
    
    // Set in cache
    err = cm.client.Set(ctx, key, data, ttl).Err()
    if err != nil {
        cm.metrics.IncError(key)
        return err
    }
    
    cm.metrics.IncSet(key)
    return nil
}
```

### 3. Cache Consistency Patterns

#### Write-Invalidate Pattern

```go
// Example Go implementation of write-invalidate pattern
func UpdateUserProfile(ctx context.Context, userID string, profile UserProfile) error {
    // Update database
    err := userRepo.UpdateProfile(ctx, userID, profile)
    if err != nil {
        return err
    }
    
    // Invalidate cache
    cacheKey := fmt.Sprintf("user:profile:%s", userID)
    err = cacheManager.Delete(ctx, cacheKey)
    if err != nil {
        // Log error but don't fail the operation
        log.Errorf("Failed to invalidate cache: %v", err)
    }
    
    // Publish invalidation event for other services
    event := CacheInvalidationEvent{
        Key: cacheKey,
        Timestamp: time.Now(),
    }
    err = eventBus.Publish(ctx, "cache.invalidation", event)
    if err != nil {
        log.Errorf("Failed to publish invalidation event: %v", err)
    }
    
    return nil
}
```

#### Write-Update Pattern

```go
// Example Go implementation of write-update pattern
func UpdateUserProfile(ctx context.Context, userID string, profile UserProfile) error {
    // Update database
    err := userRepo.UpdateProfile(ctx, userID, profile)
    if err != nil {
        return err
    }
    
    // Update cache
    cacheKey := fmt.Sprintf("user:profile:%s", userID)
    err = cacheManager.Set(ctx, cacheKey, profile, 1*time.Hour)
    if err != nil {
        // Log error but don't fail the operation
        log.Errorf("Failed to update cache: %v", err)
    }
    
    return nil
}
```

## Monitoring and Operations

### 1. Key Metrics

#### Performance Metrics

- **Hit Rate**: Percentage of cache hits vs. misses
- **Latency**: Average and percentile latency for operations
- **Throughput**: Operations per second
- **Memory Usage**: Current and peak memory usage
- **Evictions**: Rate of key evictions

#### Operational Metrics

- **Connection Count**: Current and peak connections
- **Command Statistics**: Most frequent commands
- **Error Rate**: Rate of errors by type
- **Replication Lag**: For replica nodes
- **CPU Usage**: For each node

### 2. Alerting

#### Alert Conditions

- **Low Hit Rate**: Below 80% for critical caches
- **High Latency**: P99 latency above threshold
- **High Memory Usage**: Above 80% of configured max
- **High Eviction Rate**: Sudden increase in evictions
- **Replication Issues**: Lag above threshold or disconnections
- **Node Failures**: Any node failure or degradation

### 3. Operational Procedures

#### Regular Maintenance

- **Memory Analysis**: Regular analysis of memory usage patterns
- **Key Space Analysis**: Identify hot keys and distribution issues
- **TTL Optimization**: Adjust TTLs based on hit rates and freshness needs
- **Cluster Rebalancing**: Periodic rebalancing to maintain even distribution

#### Scaling Procedures

- **Add Node**: Process for adding a new node to the cluster
- **Remove Node**: Process for safely removing a node
- **Shard Rebalancing**: Process for redistributing hash slots
- **Cross-Region Scaling**: Process for scaling across regions

## Implementation Plan

### Phase 1: Foundation

- Set up basic Redis Cluster in primary region
- Implement core caching patterns for critical services
- Establish monitoring and alerting

### Phase 2: Advanced Caching

- Implement domain-specific caching strategies
- Add multi-level caching
- Optimize cache invalidation strategies

### Phase 3: Multi-Region

- Deploy Redis Clusters in secondary regions
- Implement cross-region replication
- Configure region-aware routing

### Phase 4: Optimization

- Fine-tune cache policies based on usage patterns
- Implement advanced scaling procedures
- Optimize for specific access patterns

## Conclusion

A well-designed distributed caching strategy with Redis Clusters is essential for handling the massive scale required for billions of users. By implementing multi-level caching, appropriate cache patterns, and efficient invalidation strategies, we can ensure that our system maintains high performance and reliability while reducing database load.

The key principles of our caching strategy are:

1. **Multi-Level Caching**: Different cache levels for different latency and capacity needs
2. **Domain-Specific Strategies**: Tailored caching approaches for different data types
3. **Appropriate Cache Patterns**: Selecting the right patterns based on access characteristics
4. **Efficient Invalidation**: Ensuring cache consistency without excessive invalidation
5. **Scalable Cluster Architecture**: Designing for horizontal scalability across regions

By following these principles and implementing the strategies outlined in this document, we can build a caching layer capable of supporting billions of users while maintaining high performance and reliability.