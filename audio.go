package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const (
	pcmSampleRate    = 24000
	pcmChannelCount  = 1
	pcmBitsPerSample = 16
)

func PlayAudio(ctx context.Context, data []byte) error {
	if len(data) == 0 {
		return errors.New("没有可播放的音频数据")
	}

	filePath, err := writeTempAudio(data)
	if err != nil {
		return err
	}
	defer os.Remove(filePath)

	players := [][]string{
		{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", filePath},
		{"paplay", filePath},
		{"aplay", filePath},
		{"xdg-open", filePath},
	}

	var failures []error
	for _, args := range players {
		if _, err := exec.LookPath(args[0]); err != nil {
			failures = append(failures, err)
			continue
		}

		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		if err := cmd.Run(); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", args[0], err))
			continue
		}
		return nil
	}

	return fmt.Errorf("没有可用的音频播放器或播放失败：%v", failures)
}

func writeTempAudio(data []byte) (string, error) {
	if len(data) >= 4 && string(data[:4]) == "RIFF" {
		file, err := os.CreateTemp("", "deepin-translator-*.wav")
		if err != nil {
			return "", err
		}
		defer file.Close()
		if _, err := file.Write(data); err != nil {
			return "", err
		}
		return file.Name(), nil
	}

	wav := pcm16ToWAV(data, pcmSampleRate, pcmChannelCount, pcmBitsPerSample)
	file, err := os.CreateTemp("", "deepin-translator-*.wav")
	if err != nil {
		return "", err
	}
	defer file.Close()
	if _, err := file.Write(wav); err != nil {
		return "", err
	}
	return filepath.Abs(file.Name())
}

func writeAudioFile(path string, data []byte) error {
	if len(data) == 0 {
		return errors.New("没有可写入的音频数据")
	}
	if len(data) >= 4 && string(data[:4]) == "RIFF" {
		return os.WriteFile(path, data, 0o600)
	}
	return os.WriteFile(path, pcm16ToWAV(data, pcmSampleRate, pcmChannelCount, pcmBitsPerSample), 0o600)
}

func pcm16ToWAV(pcm []byte, sampleRate int, channels int, bitsPerSample int) []byte {
	byteRate := sampleRate * channels * bitsPerSample / 8
	blockAlign := channels * bitsPerSample / 8
	dataSize := len(pcm)
	buf := make([]byte, 44+dataSize)

	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], uint16(bitsPerSample))
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))
	copy(buf[44:], pcm)
	return buf
}

func playbackContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 2*time.Minute)
}
