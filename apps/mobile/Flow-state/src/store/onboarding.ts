import { create } from 'zustand';
import * as SecureStore from 'expo-secure-store';

const KEY = 'flowstate_onboarding';

interface OnboardingState {
  completed: boolean;
  check: () => Promise<void>;
  finish: () => Promise<void>;
}

export const useOnboarding = create<OnboardingState>((set) => ({
  completed: false,

  check: async () => {
    try {
      const val = await SecureStore.getItemAsync(KEY);
      set({ completed: val === '1' });
    } catch {
      set({ completed: false });
    }
  },

  finish: async () => {
    try {
      await SecureStore.setItemAsync(KEY, '1');
    } catch {}
    set({ completed: true });
  },
}));
