import { useState, useCallback, useRef, useEffect } from 'react';
import { Platform } from 'react-native';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { nfcService } from '@/services/nfc';
import type { NFCCardData } from '@/types';

const LAST_CARD_KEY = 'gopay_last_card';

export type NFCState = 'idle' | 'scanning' | 'success' | 'error';

export function useNFC() {
  const [nfcAvailable, setNfcAvailable] = useState(false);
  const [state, setState] = useState<NFCState>('idle');
  const [cardData, setCardData] = useState<NFCCardData | null>(null);
  const [error, setError] = useState<string | null>(null);
  const scanningRef = useRef(false);

  useEffect(() => {
    if (Platform.OS === 'android') {
      nfcService.init().then(setNfcAvailable);
    }
    // Load cached card data
    AsyncStorage.getItem(LAST_CARD_KEY).then((stored) => {
      if (stored) {
        try {
          setCardData(JSON.parse(stored));
        } catch {}
      }
    });
  }, []);

  const readCard = useCallback(async (): Promise<NFCCardData | null> => {
    if (scanningRef.current) return null;
    scanningRef.current = true;
    setState('scanning');
    setError(null);

    try {
      const data = await nfcService.readCard();
      setCardData(data);
      setState('success');
      // Cache for offline
      await AsyncStorage.setItem(LAST_CARD_KEY, JSON.stringify(data));
      return data;
    } catch (e) {
      const message = e instanceof Error ? e.message : 'Failed to read card';
      setError(message);
      setState('error');
      return null;
    } finally {
      scanningRef.current = false;
    }
  }, []);

  const cancelScan = useCallback(() => {
    nfcService.cancelRead();
    scanningRef.current = false;
    setState('idle');
  }, []);

  const clearCard = useCallback(async () => {
    setCardData(null);
    setState('idle');
    await AsyncStorage.removeItem(LAST_CARD_KEY);
  }, []);

  return {
    nfcAvailable,
    state,
    cardData,
    error,
    readCard,
    cancelScan,
    clearCard,
  };
}
