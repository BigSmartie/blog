package api

import (
	"Blog-backend/global"
	"Blog-backend/internal/model"
	"Blog-backend/pkg/utils"
	"encoding/json"
	"errors"
	"math"
	"regexp"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const backgroundSettingsKey = "cosmic_background"

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type BackgroundSettings struct {
	Quality          string   `json:"quality"`
	Density          float64  `json:"density"`
	Speed            float64  `json:"speed"`
	Brightness       float64  `json:"brightness"`
	Sphere           bool     `json:"sphere"`
	Particles        bool     `json:"particles"`
	SpherePointSize  float64  `json:"sphere_point_size"`
	SphereSizeMin    float64  `json:"sphere_size_min"`
	SphereSizeMax    float64  `json:"sphere_size_max"`
	SphereColorStart string   `json:"sphere_color_start"`
	SphereColorEnd   string   `json:"sphere_color_end"`
	ParticleCount    int      `json:"particle_count"`
	ParticleMinSize  float64  `json:"particle_min_size"`
	ParticleMaxSize  float64  `json:"particle_max_size"`
	ParticleGlow     float64  `json:"particle_glow"`
	ParticleColors   []string `json:"particle_colors"`
}

func defaultBackgroundSettings() BackgroundSettings {
	return BackgroundSettings{
		Quality:          "auto",
		Density:          0.4,
		Speed:            0.8,
		Brightness:       1.05,
		Sphere:           true,
		Particles:        true,
		SpherePointSize:  0.125,
		SphereSizeMin:    0.3,
		SphereSizeMax:    1.4,
		SphereColorStart: "#4338ca",
		SphereColorEnd:   "#38bdf8",
		ParticleCount:    70,
		ParticleMinSize:  2,
		ParticleMaxSize:  7,
		ParticleGlow:     3.5,
		ParticleColors:   []string{"#818cf8", "#38bdf8", "#c4b5fd"},
	}
}

func GetBackgroundSettings(c *gin.Context) {
	settings := defaultBackgroundSettings()
	var record model.SiteSetting
	err := global.DB.Where("setting_key = ?", backgroundSettingsKey).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		utils.Ok(c, settings)
		return
	}
	if err != nil {
		utils.Fail(c, "获取背景设置失败")
		return
	}

	if err := json.Unmarshal([]byte(record.Value), &settings); err != nil {
		settings = defaultBackgroundSettings()
	}
	utils.Ok(c, normalizeBackgroundSettings(settings))
}

func UpdateBackgroundSettings(c *gin.Context) {
	var settings BackgroundSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		utils.Fail(c, "背景设置格式错误")
		return
	}

	settings = normalizeBackgroundSettings(settings)
	payload, err := json.Marshal(settings)
	if err != nil {
		utils.Fail(c, "背景设置序列化失败")
		return
	}

	record := model.SiteSetting{SettingKey: backgroundSettingsKey}
	if err := global.DB.Where("setting_key = ?", backgroundSettingsKey).
		Assign(model.SiteSetting{Value: string(payload)}).
		FirstOrCreate(&record).Error; err != nil {
		utils.Fail(c, "保存背景设置失败")
		return
	}

	utils.Ok(c, settings)
}

func normalizeBackgroundSettings(value BackgroundSettings) BackgroundSettings {
	defaults := defaultBackgroundSettings()

	if value.Quality != "auto" && value.Quality != "low" && value.Quality != "medium" && value.Quality != "high" {
		value.Quality = defaults.Quality
	}
	value.Density = clampFloat(value.Density, 0.05, 2, defaults.Density)
	value.Speed = clampFloat(value.Speed, 0, 4, defaults.Speed)
	value.Brightness = clampFloat(value.Brightness, 0.1, 3, defaults.Brightness)
	value.SpherePointSize = clampFloat(value.SpherePointSize, 0.01, 0.5, defaults.SpherePointSize)
	value.SphereSizeMin = clampFloat(value.SphereSizeMin, 0.01, 5, defaults.SphereSizeMin)
	value.SphereSizeMax = clampFloat(value.SphereSizeMax, value.SphereSizeMin, 5, defaults.SphereSizeMax)
	value.ParticleCount = clampInt(value.ParticleCount, 4, 300, defaults.ParticleCount)
	value.ParticleMinSize = clampFloat(value.ParticleMinSize, 0.1, 32, defaults.ParticleMinSize)
	value.ParticleMaxSize = clampFloat(value.ParticleMaxSize, value.ParticleMinSize, 32, defaults.ParticleMaxSize)
	value.ParticleGlow = clampFloat(value.ParticleGlow, 0, 10, defaults.ParticleGlow)
	value.SphereColorStart = normalizeColor(value.SphereColorStart, defaults.SphereColorStart)
	value.SphereColorEnd = normalizeColor(value.SphereColorEnd, defaults.SphereColorEnd)
	value.ParticleColors = normalizeColors(value.ParticleColors, defaults.ParticleColors)

	return value
}

func clampFloat(value, min, max, fallback float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fallback
	}
	return math.Max(min, math.Min(max, value))
}

func clampInt(value, min, max, fallback int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func normalizeColor(value, fallback string) string {
	if !hexColorPattern.MatchString(value) {
		return fallback
	}
	return value
}

func normalizeColors(values, fallback []string) []string {
	if len(values) != 3 {
		return fallback
	}

	colors := make([]string, len(values))
	for index, value := range values {
		if !hexColorPattern.MatchString(value) {
			return fallback
		}
		colors[index] = value
	}
	return colors
}
