package stations

import (
	"context"
	"fmt"

	"github.com/kostixgym/waysfinder/internal/yandex"
)

const batchSize = 1000

func Refresh(ctx context.Context, yc *yandex.Client, repo *Storage) error {
	root, err := yc.StationsList(ctx)
	if err != nil {
		return err
	}

	var (
		batch []StationRow
		total int
	)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := repo.UpsertBatch(ctx, batch); err != nil {
			return err
		}
		total += len(batch)
		fmt.Println("stations batch:", total)
		batch = batch[:0]
		return nil
	}

	for _, country := range root.Countries {
		for _, region := range country.Regions {
			for _, s := range region.Settlements {
				if s.Codes.YandexCode == "" || s.Title == "" {
					continue
				}
				batch = append(batch, StationRow{
					Code:    s.Codes.YandexCode,
					Title:   s.Title,
					Country: country.Title,
					Region:  region.Title,
				})
				if len(batch) >= batchSize {
					if err := flush(); err != nil {
						return err
					}
				}
			}
		}
	}
	return flush()
}
