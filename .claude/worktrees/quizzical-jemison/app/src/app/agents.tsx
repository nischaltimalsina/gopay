import React, { useCallback, useEffect, useState } from 'react';
import {
  View,
  Text,
  FlatList,
  StyleSheet,
  Pressable,
  ActivityIndicator,
  RefreshControl,
  Linking,
  Platform,
} from 'react-native';
import * as Location from 'expo-location';
import { colors } from '@/theme/colors';
import { spacing, fontSize, radius } from '@/theme/spacing';
import { EmptyState } from '@/components/EmptyState';
import { getAgents } from '@/api/agents';
import type { Agent } from '@/types';

interface AgentWithDistance extends Agent {
  distance?: number; // km
}

export default function AgentsScreen() {
  const [agents, setAgents] = useState<AgentWithDistance[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [userLocation, setUserLocation] = useState<{
    latitude: number;
    longitude: number;
  } | null>(null);

  const fetchLocation = useCallback(async () => {
    try {
      const { status } = await Location.requestForegroundPermissionsAsync();
      if (status !== 'granted') return;
      const loc = await Location.getCurrentPositionAsync({
        accuracy: Location.Accuracy.Balanced,
      });
      setUserLocation({
        latitude: loc.coords.latitude,
        longitude: loc.coords.longitude,
      });
    } catch {}
  }, []);

  const fetchAgents = useCallback(async () => {
    try {
      const res = await getAgents({ status: 'active' });
      setAgents(res.agents || []);
      setError(null);
    } catch {
      setError('Could not load agents. Check your connection.');
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, []);

  useEffect(() => {
    fetchLocation();
    fetchAgents();
  }, [fetchLocation, fetchAgents]);

  // Calculate distances when we have location
  useEffect(() => {
    if (!userLocation || agents.length === 0) return;
    setAgents((prev) =>
      prev
        .map((agent) => {
          if (!agent.location) return agent;
          // Try to parse "lat,lng" from location string
          const parts = agent.location.split(',').map((s) => parseFloat(s.trim()));
          if (parts.length !== 2 || isNaN(parts[0]) || isNaN(parts[1])) return agent;
          const distance = haversine(
            userLocation.latitude,
            userLocation.longitude,
            parts[0],
            parts[1],
          );
          return { ...agent, distance };
        })
        .sort((a, b) => (a.distance ?? Infinity) - (b.distance ?? Infinity)),
    );
  }, [userLocation]);

  const openInMaps = useCallback((agent: AgentWithDistance) => {
    if (!agent.location) return;
    const parts = agent.location.split(',').map((s) => s.trim());
    if (parts.length !== 2) return;
    const [lat, lng] = parts;
    const url = Platform.select({
      android: `geo:${lat},${lng}?q=${lat},${lng}(${encodeURIComponent(agent.name)})`,
      default: `https://maps.google.com/?q=${lat},${lng}`,
    });
    Linking.openURL(url);
  }, []);

  const handleRefresh = useCallback(() => {
    setRefreshing(true);
    fetchAgents();
  }, [fetchAgents]);

  if (loading) {
    return (
      <View style={styles.center}>
        <ActivityIndicator size="large" color={colors.primary} />
      </View>
    );
  }

  if (error) {
    return (
      <View style={styles.screen}>
        <EmptyState icon="🌐" title="Offline" message={error} />
        <Pressable onPress={() => { setLoading(true); fetchAgents(); }} style={styles.retryBtn}>
          <Text style={styles.retryText}>Retry</Text>
        </Pressable>
      </View>
    );
  }

  return (
    <View style={styles.screen}>
      <FlatList
        data={agents}
        keyExtractor={(item) => String(item.id)}
        renderItem={({ item }) => (
          <Pressable style={styles.agentCard} onPress={() => openInMaps(item)}>
            <View style={styles.agentIcon}>
              <Text style={{ fontSize: 24 }}>🏪</Text>
            </View>
            <View style={styles.agentInfo}>
              <Text style={styles.agentName}>{item.name}</Text>
              <Text style={styles.agentLocation}>{item.location || 'No location'}</Text>
              {item.status && (
                <View
                  style={[
                    styles.statusBadge,
                    {
                      backgroundColor:
                        item.status === 'active' ? colors.success + '20' : colors.textMuted + '20',
                    },
                  ]}
                >
                  <Text
                    style={[
                      styles.statusText,
                      {
                        color: item.status === 'active' ? colors.success : colors.textMuted,
                      },
                    ]}
                  >
                    {item.status}
                  </Text>
                </View>
              )}
            </View>
            {item.distance != null && (
              <Text style={styles.distance}>
                {item.distance < 1
                  ? `${Math.round(item.distance * 1000)}m`
                  : `${item.distance.toFixed(1)}km`}
              </Text>
            )}
          </Pressable>
        )}
        refreshControl={
          <RefreshControl
            refreshing={refreshing}
            onRefresh={handleRefresh}
            tintColor={colors.primary}
            colors={[colors.primary]}
          />
        }
        ListEmptyComponent={
          <EmptyState icon="📍" title="No Agents" message="No top-up agents found nearby." />
        }
        contentContainerStyle={styles.list}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
      />
    </View>
  );
}

/** Haversine distance in km */
function haversine(lat1: number, lon1: number, lat2: number, lon2: number): number {
  const R = 6371;
  const dLat = toRad(lat2 - lat1);
  const dLon = toRad(lon2 - lon1);
  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLon / 2) * Math.sin(dLon / 2);
  return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

function toRad(deg: number): number {
  return (deg * Math.PI) / 180;
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  center: {
    flex: 1,
    backgroundColor: colors.background,
    justifyContent: 'center',
    alignItems: 'center',
  },
  list: {
    padding: spacing.md,
    flexGrow: 1,
  },
  agentCard: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: radius.lg,
    padding: spacing.md,
  },
  agentIcon: {
    width: 48,
    height: 48,
    borderRadius: radius.md,
    backgroundColor: colors.primary + '15',
    justifyContent: 'center',
    alignItems: 'center',
    marginRight: spacing.md,
  },
  agentInfo: {
    flex: 1,
  },
  agentName: {
    fontSize: fontSize.md,
    fontWeight: '700',
    color: colors.text,
  },
  agentLocation: {
    fontSize: fontSize.xs,
    color: colors.textSecondary,
    marginTop: 2,
  },
  statusBadge: {
    alignSelf: 'flex-start',
    paddingHorizontal: spacing.sm,
    paddingVertical: 1,
    borderRadius: radius.full,
    marginTop: spacing.xs,
  },
  statusText: {
    fontSize: 10,
    fontWeight: '700',
    textTransform: 'uppercase',
  },
  distance: {
    fontSize: fontSize.sm,
    fontWeight: '700',
    color: colors.primary,
    marginLeft: spacing.sm,
  },
  separator: {
    height: spacing.sm,
  },
  retryBtn: {
    alignSelf: 'center',
    backgroundColor: colors.primary,
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.sm,
    borderRadius: radius.md,
    marginTop: spacing.md,
  },
  retryText: {
    fontSize: fontSize.md,
    fontWeight: '600',
    color: '#fff',
  },
});
