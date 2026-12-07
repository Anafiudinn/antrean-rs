const audioPath = (path) => encodeURI(`/audio/${path}`);

const NUMBER_AUDIO = {
  1: 'satu1.mp3',
  2: 'dua2.mp3',
  3: '3.mp3',
  4: '4.mp3',
  5: 'lima.mp3',
  6: 'enam.mp3',
  7: 'tujuh.mp3',
  8: 'delapan.mp3',
  9: 'sembilan.mp3',
  10: '10.mp3',
  11: 'sebelas.mp3',
  20: 'duapuluh.mp3',
  30: 'tigapuluh.mp3',
  40: 'empatpuluh.mp3',
  50: 'limapuluh.mp3',
  60: 'enampuluh.mp3',
  70: 'tujuhpuluh.mp3',
  80: 'delapanpuluh.mp3',
  90: 'sembilanpuluh.mp3',
  100: 'seratus.mp3',
};

const numberAudio = (value) => {
  const number = Number.parseInt(value, 10);
  if (!Number.isFinite(number) || number < 1 || number > 999) return [];
  if (NUMBER_AUDIO[number]) return [`angka/${NUMBER_AUDIO[number]}`];
  if (number < 20) return [`angka/${NUMBER_AUDIO[number - 10]}`, 'angka/belas.mp3'];
  if (number < 100) return [`angka/${NUMBER_AUDIO[number - (number % 10)]}`, ...numberAudio(number % 10)];
  if (number < 200) return ['angka/seratus.mp3', ...numberAudio(number - 100)];
  return [...numberAudio(Math.floor(number / 100)), 'angka/ratus.mp3', ...numberAudio(number % 100)];
};

const queueAudio = (queueNumber) => {
  const match = String(queueNumber || '').trim().match(/^([a-z])\s*[- ]?\s*(\d+)$/i);
  if (!match) return [];
  const letter = match[1].toLowerCase();
  const letterFile = { a: 'huruf a.mp3', b: 'huruf b.mp3', c: 'huruf c.mp3' }[letter];
  return letterFile ? [`huruf/${letterFile}`, ...numberAudio(match[2])] : numberAudio(match[2]);
};

const deskAudio = (deskName) => {
  const number = String(deskName || '').match(/\d+/)?.[0];
  return number ? numberAudio(number) : [];
};

let activeAudio = null;
let announcementChain = Promise.resolve();

// Browser hanya mengizinkan audio otomatis setelah ada interaksi pengguna.
// Pemanasan ini tidak bersuara dan cukup dilakukan sekali di layar display.
export const unlockCallAudio = async () => {
  const audio = new Audio(audioPath('bel/suara-bel-awal.mp3'));
  audio.volume = 0;
  try {
    await audio.play();
    audio.pause();
    audio.currentTime = 0;
    return true;
  } catch (error) {
    console.warn('Suara belum dapat diaktifkan:', error);
    return false;
  }
};

const playFile = (path) => new Promise((resolve) => {
  const audio = new Audio(audioPath(path));
  activeAudio = audio;
  const done = () => {
    audio.onended = null;
    audio.onerror = null;
    if (activeAudio === audio) activeAudio = null;
    resolve();
  };
  audio.onended = done;
  audio.onerror = done;
  audio.play().catch(done);
});

export const callAudioFiles = (queueNumber, deskName) => [
  'bel/suara-bel-awal.mp3',
  'Nomer antrean.mp3',
  ...queueAudio(queueNumber),
  'Silahkan menuju ke counter.mp3',
  ...deskAudio(deskName),
  'bel/suara-bel-akhir.mp3',
];

export const announceQueue = (queueNumber, deskName) => {
  const files = callAudioFiles(queueNumber, deskName);
  announcementChain = announcementChain.then(async () => {
    for (const file of files) await playFile(file);
  });
  return announcementChain;
};

export const stopAnnouncement = () => {
  activeAudio?.pause();
  activeAudio = null;
  announcementChain = Promise.resolve();
};
