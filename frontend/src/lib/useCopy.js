import { useCallback, useEffect, useState } from 'react';
import { api } from './api.js';

// BCP-47 tags the caller side speaks to the server: the dictionary name maps to the tag the Sarvam models
// use (Saaras v4 transcription, sarvam-105b extraction, Bulbul v4 Flash voice). Names the voice model does
// not support simply send no tag, so the server keeps its configured default.
const LOCALE_TAGS = {
  English: 'en-IN',
  Hindi: 'hi-IN',
  Tamil: 'ta-IN',
  Malayalam: 'ml-IN',
  Bengali: 'bn-IN',
  Gujarati: 'gu-IN',
  Kannada: 'kn-IN',
  Marathi: 'mr-IN',
  Odia: 'od-IN',
  Punjabi: 'pa-IN',
  Telugu: 'te-IN',
  Assamese: 'as-IN',
  Urdu: 'ur-IN'
};

const TAG_NAMES = {
  'hi-IN': 'Hindi',
  'ta-IN': 'Tamil',
  'ml-IN': 'Malayalam',
  'hi-Latn': 'Hinglish',
  'en-IN': 'English'
};

// Latin-script Hinglish words: two distinct markers mean the message is code-mixed Hindi-English rather than
// plain English. This is a hint for the interface only; the request extraction and Saaras v4 detect the
// language themselves on the server.
const HINGLISH_MARKERS = [
  'mujhe', 'mujhko', 'chahiye', 'chaiye', 'chahie', 'paani', 'pani', 'botal', 'bhej', 'bhejo', 'bhejiye', 'karo',
  'kardo', 'nahi', 'haan', 'mein', 'jaldi', 'khatam', 'sabun', 'kapda', 'tanki', 'khali', 'tuta', 'toota', 'raha',
  'raha', 'kitna', 'kitne', 'kahan', 'kaise', 'aap', 'mera', 'meri', 'ek', 'do', 'teen', 'chaar', 'paanch', 'saat'
];

// Romanized Tamil and Malayalam words, read in Latin letters ("enakku thanneerum thundum vendum"): two distinct
// markers in one language switch the interface to that language's approved copy. The server model makes the
// authoritative language decision for the saved request; this keeps the visible page in step while typing.
const ROMANIZED_MARKERS = {
  Tamil: [
    'enakku', 'enakke', 'vendum', 'thanneer', 'thanneerum', 'thanni', 'thannir', 'thundu', 'thundum', 'tundu',
    'irukku', 'iruku', 'romba', 'konjam', 'kudunga', 'kodunga', 'anuppunga', 'pannunga', 'illai', 'illa', 'aama',
    'seri', 'enna', 'epdi', 'enga', 'yaaru', 'evlo', 'evalo', 'vandhu', 'poganum', 'vaanga', 'mudiyala', 'rendu'
  ],
  Malayalam: [
    'enikku', 'enik', 'venam', 'venum', 'vellam', 'thorthu', 'thorth', 'onnu', 'randu', 'moonnu', 'naalu', 'njan',
    'ente', 'evide', 'enthu', 'aano', 'undu', 'kurachu', 'kodukkuka', 'ayakkuka', 'ayakku', 'cheyyanam', 'pattilla'
  ],
  Hindi: HINGLISH_MARKERS
};

const LANGUAGE_NAMES = {
  'hi-IN': 'Hindi',
  'hi-Latn': 'Hinglish',
  'ta-IN': 'Tamil',
  'ta-Latn': 'Tamil',
  'ml-IN': 'Malayalam',
  'ml-Latn': 'Malayalam',
  'en-IN': 'English'
};

// detectRomanized picks the Indian language whose romanized markers appear at least twice in Latin-script text.
function detectRomanized(words) {
  let best = '';
  let bestCount = 0;
  for (const [language, markers] of Object.entries(ROMANIZED_MARKERS)) {
    const found = new Set(words.filter((word) => markers.includes(word)));
    if (found.size > bestCount) {
      best = language;
      bestCount = found.size;
    }
  }
  return bestCount >= 2 ? best : '';
}

// translateItemName translates a catalog item name with the approved corpus. A longer catalog name falls back
// to its approved suffix ("Drinking water bottle" -> "Water bottle" -> "bottle") and then to the English name.
function translateItemName(t, name) {
  if (!name) return '';
  const direct = t(name);
  if (direct !== name) return direct;
  const words = String(name).trim().split(/\s+/);
  for (let start = 1; start < words.length; start += 1) {
    const suffix = words.slice(start).join(' ');
    for (const candidate of [suffix, suffix.charAt(0).toUpperCase() + suffix.slice(1)]) {
      const translated = t(candidate);
      if (translated !== candidate) return translated;
    }
  }
  return name;
}

// Caller presentation language. The approved corpus keys copy by its English source text, so t() looks a
// string up verbatim and falls back to that English source when a key is missing. Canonical values (counts,
// room codes, references, service codes) are never translated, and switching language must not change the
// draft, the revision or the canonical facts.
export function useCopy() {
  const [locale, setLocaleState] = useState(() => sessionStorage.getItem('deskfirework.locale') || 'auto');
  const [locales, setLocales] = useState([]);
  const [entries, setEntries] = useState(null);
  const [notice, setNotice] = useState('');
  const [detected, setDetected] = useState('');
  const [detectedTag, setDetectedTag] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    api
      .copyLocales()
      .then((result) => {
        if (!cancelled) {
          setLocales(result.locales || []);
          setNotice(result.notice || '');
        }
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (locale === 'auto' || locale === 'en') {
      setEntries(null);
      return;
    }
    let cancelled = false;
    api
      .copyDictionary(locale)
      .then((result) => {
        if (!cancelled) setEntries(result.entries || {});
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
    };
  }, [locale]);

  const setEntriesFor = useCallback((name) => {
    api
      .copyDictionary(name)
      .then((result) => setEntries(result.entries || {}))
      .catch(() => {});
  }, []);

  // applyTag records the detected tag and, on Automatic, switches the approved interface copy. Native-script
  // and romanized Tamil/Malayalam both use that language's approved copy; Hinglish keeps the English copy
  // because the corpus has no Hinglish dictionary; everything else stays on the English source.
  const applyTag = useCallback((tag, name) => {
    setDetected(name);
    setDetectedTag(tag);
    if (locale !== 'auto') return;
    const base = tag.split('-')[0].toLowerCase();
    const latin = /-latn/i.test(tag);
    if (base === 'hi') {
      if (latin) setEntries(null);
      else if (locales.includes('Hindi')) setEntriesFor('Hindi');
      return;
    }
    if (base === 'ta' && locales.includes('Tamil')) {
      setEntriesFor('Tamil');
      return;
    }
    if (base === 'ml' && locales.includes('Malayalam')) {
      setEntriesFor('Malayalam');
      return;
    }
    if (base === 'en') setEntries(null);
  }, [locale, locales, setEntriesFor]);

  // Automatic follows what the caller typed: a clear script (Devanagari, Tamil, Malayalam) or romanized
  // Tamil/Malayalam/Hinglish words. The saved request's language comes from the server model, which is
  // authoritative; this keeps the visible copy in step while typing.
  const followInput = useCallback((text) => {
    if (!text) return;
    if (/[\u0900-\u097F]/.test(text)) {
      applyTag('hi-IN', 'Hindi');
      return;
    }
    if (/[\u0B80-\u0BFF]/.test(text)) {
      applyTag('ta-IN', 'Tamil');
      return;
    }
    if (/[\u0D00-\u0D7F]/.test(text)) {
      applyTag('ml-IN', 'Malayalam');
      return;
    }
    if (!/[\u0080-\uFFFF]/.test(text)) {
      const words = text.toLowerCase().split(/[^a-z]+/).filter(Boolean);
      const romanized = detectRomanized(words);
      if (romanized === 'Tamil') {
        applyTag('ta-Latn', 'Tamil');
        return;
      }
      if (romanized === 'Malayalam') {
        applyTag('ml-Latn', 'Malayalam');
        return;
      }
      if (romanized === 'Hindi') {
        applyTag('hi-Latn', 'Hinglish');
        return;
      }
    }
    applyTag('', '');
  }, [applyTag]);

  // followLanguage records the language tag the server detected (Saaras v4 speech language_code or the draft
  // provenance language from sarvam-105b extraction) and switches the interface on Automatic.
  const followLanguage = useCallback((code) => {
    const raw = String(code || '').trim();
    if (!raw) return;
    const lower = raw.toLowerCase();
    let tag = '';
    if (lower === 'hinglish' || lower.startsWith('hi-latn')) tag = 'hi-Latn';
    else if (lower.startsWith('hi')) tag = 'hi-IN';
    else if (lower.startsWith('ta-latn')) tag = 'ta-Latn';
    else if (lower.startsWith('ta')) tag = 'ta-IN';
    else if (lower.startsWith('ml-latn')) tag = 'ml-Latn';
    else if (lower.startsWith('ml')) tag = 'ml-IN';
    else if (lower.startsWith('en')) tag = 'en-IN';
    else tag = raw;
    applyTag(tag, LANGUAGE_NAMES[tag] || TAG_NAMES[tag] || '');
  }, [applyTag]);

  const setLocale = useCallback((next) => {
    setLocaleState(next);
    sessionStorage.setItem('deskfirework.locale', next);
    if (next === 'auto' || next === 'en') setEntries(null);
  }, []);

  const t = useCallback(
    (source, args) => {
      const template = entries?.[source] || source;
      if (!args) return template;
      // Positional {v0} placeholders and named {item} placeholders both resolve from the same argument bag,
      // so a generated question like "How many towel should we bring?" can use the approved template.
      return template.replace(/\{(\w+)\}/g, (match, name) => {
        const value = args[name] !== undefined ? args[name] : Number.isNaN(Number(name)) ? undefined : args[Number(name)];
        return value === undefined ? match : String(value);
      });
    },
    [entries]
  );

  // questionCopy picks the approved template for the server's question key, keeping canonical values intact.
  // The catalog item name is translated when the corpus has it: "Towel" directly, and a longer name such as
  // "Drinking water bottle" finds its approved suffix ("Water bottle") instead of staying English.
  const questionCopy = useCallback(
    (question) => {
      if (!question) return '';
      if (question.copy_key === 'ask.quantity') {
        return t('How many {item}?', { item: translateItemName(t, question.item_name) || 'item' });
      }
      if (question.copy_key === 'ask.room') return t('Which room or ward?');
      return t(question.fallback);
    },
    [t]
  );

  // The language tag sent with a draft (language_hint) and with an assistant call turn (language_code): an
  // explicit locale choice wins; on Automatic the detected tag follows the text or transcription, and a
  // blank tag lets the server keep its configured default.
  const languageCode = locale === 'auto' ? detectedTag : LOCALE_TAGS[locale] || '';

  return {
    locale,
    locales,
    setLocale,
    t,
    questionCopy,
    followInput,
    followLanguage,
    languageCode,
    notice,
    detected,
    error,
    active: entries ? locale : 'en'
  };
}
