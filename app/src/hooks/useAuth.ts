import { useState, useEffect, useCallback } from 'react';
import * as LocalAuthentication from 'expo-local-authentication';
import * as SecureStore from 'expo-secure-store';

const AUTH_ENABLED_KEY = 'gopay_auth_enabled';

export function useAuth() {
  const [authEnabled, setAuthEnabled] = useState(false);
  const [biometricAvailable, setBiometricAvailable] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    (async () => {
      const [hasHardware, isEnrolled, stored] = await Promise.all([
        LocalAuthentication.hasHardwareAsync(),
        LocalAuthentication.isEnrolledAsync(),
        SecureStore.getItemAsync(AUTH_ENABLED_KEY),
      ]);
      const available = hasHardware && isEnrolled;
      setBiometricAvailable(available);
      const enabled = stored === 'true' && available;
      setAuthEnabled(enabled);
      // If auth not enabled, auto-authenticate
      if (!enabled) setIsAuthenticated(true);
      setLoading(false);
    })();
  }, []);

  const authenticate = useCallback(async (): Promise<boolean> => {
    if (!authEnabled) {
      setIsAuthenticated(true);
      return true;
    }
    try {
      const result = await LocalAuthentication.authenticateAsync({
        promptMessage: 'Authenticate to access GoPay',
        fallbackLabel: 'Use PIN',
        disableDeviceFallback: false,
      });
      setIsAuthenticated(result.success);
      return result.success;
    } catch {
      return false;
    }
  }, [authEnabled]);

  const toggleAuth = useCallback(async (enable: boolean) => {
    if (enable) {
      // Verify biometric before enabling
      const result = await LocalAuthentication.authenticateAsync({
        promptMessage: 'Verify to enable biometric lock',
        disableDeviceFallback: false,
      });
      if (!result.success) return false;
    }
    await SecureStore.setItemAsync(AUTH_ENABLED_KEY, String(enable));
    setAuthEnabled(enable);
    return true;
  }, []);

  return {
    authEnabled,
    biometricAvailable,
    isAuthenticated,
    loading,
    authenticate,
    toggleAuth,
  };
}
