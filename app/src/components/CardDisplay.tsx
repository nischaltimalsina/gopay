import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
import { colors } from '@/theme/colors';
import { spacing, radius, fontSize } from '@/theme/spacing';
import { formatNPR, formatCardUID, formatDate, cardTypeName } from '@/utils/format';
import type { NFCCardData } from '@/types';

interface CardDisplayProps {
  card: NFCCardData;
}

const CARD_TYPE_COLORS: Record<number, string> = {
  0x01: colors.cardGeneral,
  0x02: colors.cardStudent,
  0x03: colors.cardSenior,
};

export function CardDisplay({ card }: CardDisplayProps) {
  const accent = CARD_TYPE_COLORS[card.cardType] || colors.primary;
  const typeName = cardTypeName(card.cardType);

  return (
    <View style={[styles.card, { borderColor: accent }]}>
      <View style={styles.header}>
        <View style={styles.brandRow}>
          <Text style={styles.brand}>GoPay</Text>
          <View style={[styles.typeBadge, { backgroundColor: accent }]}>
            <Text style={styles.typeText}>{typeName}</Text>
          </View>
        </View>
        <Text style={styles.uid}>{formatCardUID(card.uid)}</Text>
      </View>

      <View style={styles.balanceSection}>
        <Text style={styles.balanceLabel}>Balance</Text>
        <Text style={styles.balanceAmount}>{formatNPR(card.balance)}</Text>
      </View>

      <View style={styles.footer}>
        <View>
          <Text style={styles.footerLabel}>Issued</Text>
          <Text style={styles.footerValue}>{formatDate(card.issueDate)}</Text>
        </View>
        <View style={styles.footerRight}>
          <Text style={styles.footerLabel}>Expires</Text>
          <Text style={styles.footerValue}>{formatDate(card.expiryDate)}</Text>
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
    borderRadius: radius.lg,
    borderWidth: 1.5,
    padding: spacing.lg,
    marginHorizontal: spacing.md,
    marginVertical: spacing.sm,
    shadowColor: '#000',
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0.3,
    shadowRadius: 8,
    elevation: 8,
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'flex-start',
    marginBottom: spacing.xl,
  },
  brandRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
  },
  brand: {
    fontSize: fontSize.lg,
    fontWeight: '700',
    color: colors.text,
    letterSpacing: 1,
  },
  typeBadge: {
    paddingHorizontal: spacing.sm,
    paddingVertical: 2,
    borderRadius: radius.full,
  },
  typeText: {
    fontSize: fontSize.xs,
    fontWeight: '600',
    color: colors.background,
  },
  uid: {
    fontSize: fontSize.sm,
    color: colors.textSecondary,
    fontFamily: 'monospace',
  },
  balanceSection: {
    alignItems: 'center',
    marginBottom: spacing.xl,
  },
  balanceLabel: {
    fontSize: fontSize.sm,
    color: colors.textSecondary,
    marginBottom: spacing.xs,
  },
  balanceAmount: {
    fontSize: fontSize.display,
    fontWeight: '700',
    color: colors.text,
    letterSpacing: -1,
  },
  footer: {
    flexDirection: 'row',
    justifyContent: 'space-between',
  },
  footerRight: {
    alignItems: 'flex-end',
  },
  footerLabel: {
    fontSize: fontSize.xs,
    color: colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 0.5,
  },
  footerValue: {
    fontSize: fontSize.sm,
    color: colors.textSecondary,
    marginTop: 2,
  },
});
