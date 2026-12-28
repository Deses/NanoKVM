import { ChangeEvent, useEffect, useRef, useState } from 'react';
import { Button, Divider, Input } from 'antd';
import type { InputRef } from 'antd';
import clsx from 'clsx';
import { useSetAtom } from 'jotai';
import { DownloadIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { downloadImage, imageEnabled, statusImage } from '@/api/download.ts';
import { isKeyboardEnableAtom } from '@/jotai/keyboard.ts';
import { MenuItem } from '@/components/menu-item.tsx';

export const DownloadImage = () => {
  const { t } = useTranslation();
  const setIsKeyboardEnable = useSetAtom(isKeyboardEnableAtom);

  const [input, setInput] = useState('');
  const [status, setStatus] = useState('');
  const [log, setLog] = useState('');
  const [diskEnabled, setDiskEnabled] = useState(false);
  const [popoverKey, setPopoverKey] = useState(0);

  const inputRef = useRef<InputRef>(null);

  const intervalId = useRef<NodeJS.Timeout | undefined>(undefined);

  useEffect(() => {
    checkDiskEnabled();
    return stopPolling;
  }, []);

  const generation = useRef(0);

  function stopPolling() {
    generation.current++;
    clearInterval(intervalId.current);
    intervalId.current = undefined;
  }

  function checkDiskEnabled() {
    imageEnabled()
      .then((res) => {
        setDiskEnabled(res.data.enabled);
      })
      .catch(() => {
        setDiskEnabled(false);
      });
  }

  function handleOpenChange(open: boolean) {
    if (open) {
      stopPolling();
      checkDiskEnabled();
      getDownloadStatus();
      if (!intervalId.current) {
        intervalId.current = setInterval(getDownloadStatus, 2500);
      }
      setIsKeyboardEnable(false);
      setPopoverKey((prevKey) => prevKey + 1); // Force re-render
    } else {
      setInput('');
      setStatus('');
      setLog('');

      setIsKeyboardEnable(true);
      stopPolling();
    }
  }

  function handleChange(e: ChangeEvent<HTMLInputElement>) {
    setInput(e.target.value);
  }

  function getDownloadStatus() {
    const run = generation.current;
    statusImage().then((rsp) => {
      if (run !== generation.current) return;
      if (rsp.data.status) {
        setStatus(rsp.data.status);
        if (rsp.data.status === 'in_progress') {
          // Check if rsp has a percentage value
          if (rsp.data.percentage) {
            setLog('Downloading (' + rsp.data.percentage + ')' + ': ' + rsp.data.file);
          } else {
            setLog('Downloading' + ': ' + rsp.data.file);
          }
          setInput(rsp.data.file);
        }
        if (rsp.data.status === 'failed') {
          setLog('Failed');
          stopPolling();
        }
        if (rsp.data.status === 'idle') {
          setLog(''); // Clear the log
          stopPolling();
        }
      }
    });
  }

  function download(url?: string) {
    if (!url) return;

    setStatus('in_progress');
    setLog('Downloading: ' + url);
    stopPolling();
    const run = generation.current;

    downloadImage(url)
      .then((rsp) => {
        if (run !== generation.current) return;
        if (rsp.code !== 0) throw new Error(rsp.msg);
        getDownloadStatus();
        // Start the interval to check the download status
        if (!intervalId.current) {
          intervalId.current = setInterval(getDownloadStatus, 2500);
        }
      })
      .catch(() => {
        if (run !== generation.current) return;
        stopPolling();
        setStatus('failed');
        setLog('Failed');
      });
  }

  const content = (
    <div key={popoverKey} className="min-w-[300px]">
      <div className="flex items-center justify-between px-1">
        <span className="text-base font-bold text-neutral-300">{t('download.title')}</span>
      </div>

      <Divider style={{ margin: '10px 0 10px 0' }} />

      {!diskEnabled ? (
        <div className="text-red-500">{t('download.disabled')}</div>
      ) : (
        <>
          <div className="pb-1 text-neutral-500">{t('download.input')}</div>
          <div className="flex items-center space-x-1">
            <Input
              ref={inputRef}
              value={input}
              onChange={handleChange}
              disabled={status === 'in_progress'}
            />
            <Button
              type="primary"
              onClick={() => download(input)}
              disabled={status === 'in_progress'}
            >
              {t('download.ok')}
            </Button>
          </div>
        </>
      )}
      <div className={clsx('py-2')}>
        {status && (
          <div
            className={clsx(
              'max-w-[300px] break-words text-sm',
              status === 'failed' ? 'text-red-500' : 'text-green-500'
            )}
          >
            {log}
          </div>
        )}
      </div>
    </div>
  );

  return (
    <MenuItem
      title={t('download.title')}
      icon={<DownloadIcon size={18} />}
      content={content}
      onOpenChange={handleOpenChange}
    />
  );
};
