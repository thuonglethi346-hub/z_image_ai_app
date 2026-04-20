<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://z-image-ai.app';

    public static function getInfo(): array
    {
        return [
            'name' => 'z_image_ai_app',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Metadata package for https://z-image-ai.app.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
