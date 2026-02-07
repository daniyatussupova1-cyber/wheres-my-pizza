package worker

import (
	"context"

	"tracking-service/internal/entity"
	"tracking-service/internal/ports"
	"tracking-service/internal/usecase"
)

type WorkerService struct {
	workerRepository ports.WorkerRepository
}

func NewOrderService(repository ports.WorkerRepository) usecase.WorkerService {
	return &WorkerService{
		workerRepository: repository,
	}
}

func (w *WorkerService) GetAllWorkers(ctx context.Context) ([]entity.KitchenWorker, error) {
	workers, err := w.workerRepository.GetAllWorkers(ctx)
	if err != nil {
		return nil, err
	}

	return workers, nil
}
