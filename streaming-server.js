const NodeMediaServer = require('node-media-server');
const fs = require('fs');
const path = require('path');
const { spawn } = require('child_process');

// 确保存储目录存在
const storagePath = './storage';
const livePath = path.join(storagePath, 'live');
const thumbnailsPath = path.join(storagePath, 'thumbnails');

[storagePath, livePath, thumbnailsPath].forEach(dir => {
    if (!fs.existsSync(dir)) {
        fs.mkdirSync(dir, { recursive: true });
    }
});

// 流媒体服务器配置
const config = {
    rtmp: {
        port: 1935,
        chunk_size: 60000,
        gop_cache: true,
        ping: 30,
        ping_timeout: 60
    },
    http: {
        port: 8088,
        allow_origin: '*'
    },
    trans: {
        ffmpeg: '/opt/homebrew/bin/ffmpeg',
        tasks: [
            {
                app: 'live',
                hls: true,
                hlsFlags: '[hls_time=2:hls_list_size=6:hls_flags=delete_segments]'
            }
        ]
    },
    auth: {
        api: false,
        api_user: 'admin',
        api_pass: 'admin',
        play: false,
        publish: false
    }
};

// 创建流媒体服务器
const nms = new NodeMediaServer(config);

// 事件处理
nms.on('preConnect', (id, args) => {
    console.log('[NodeEvent on preConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('postConnect', (id, args) => {
    console.log('[NodeEvent on postConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('doneConnect', (id, args) => {
    console.log('[NodeEvent on doneConnect]', `id=${id} args=${JSON.stringify(args)}`);
});

nms.on('prePublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on prePublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    // 验证流密钥（这里可以添加验证逻辑）
    const streamKey = StreamPath.split('/')[2];
    console.log(`Stream key: ${streamKey}`);
    
    // 创建流目录
    const streamDir = path.join(livePath, streamKey);
    if (!fs.existsSync(streamDir)) {
        fs.mkdirSync(streamDir, { recursive: true });
    }
});

nms.on('postPublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on postPublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
    
    // 生成缩略图
    const streamKey = StreamPath.split('/')[2];
    generateThumbnail(streamKey);
});

nms.on('donePublish', (id, StreamPath, args) => {
    console.log('[NodeEvent on donePublish]', `id=${id} StreamPath=${StreamPath} args=${JSON.stringify(args)}`);
});

// 生成缩略图
function generateThumbnail(streamKey) {
    const inputUrl = `rtmp://localhost:1935/live/${streamKey}`;
    const outputPath = path.join(thumbnailsPath, `${streamKey}.jpg`);
    
    const ffmpeg = spawn(config.trans.ffmpeg, [
        '-i', inputUrl,
        '-ss', '00:00:01',
        '-vframes', '1',
        '-q:v', '2',
        '-y',
        outputPath
    ]);
    
    ffmpeg.on('error', (err) => {
        console.error('FFmpeg error:', err);
    });
    
    ffmpeg.on('close', (code) => {
        if (code === 0) {
            console.log(`Thumbnail generated: ${outputPath}`);
        } else {
            console.error(`FFmpeg process exited with code ${code}`);
        }
    });
}

// 启动服务器
nms.run();

console.log('🎥 流媒体服务器启动成功！');
console.log(`📡 RTMP推流地址: rtmp://localhost:${config.rtmp.port}/live/[stream_key]`);
console.log(`📺 HLS播放地址: http://localhost:${config.http.port}/live/[stream_key]/index.m3u8`);
console.log(`💾 存储路径: ${storagePath}`);
