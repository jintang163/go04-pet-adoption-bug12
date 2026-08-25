package service_test

import (
	"context"
	"errors"
	"testing"

	"go04-pet-adoption/internal/model"
)

func TestCanceledApplicationRequestDoesNotCreatePersistentState(t *testing.T) {
	ctx, svc, mem, hasher := setup(t)
	sh, err := mem.CreateShelter(ctx, model.Shelter{Name: "取消测试站", Status: model.ShelterActive})
	if err != nil {
		t.Fatal(err)
	}
	staff := mustStaff(t, ctx, mem, hasher, "ctxstaff", sh.ID)
	adopter := mustAdopter(t, ctx, svc, "ctxadopter", model.HousingHouse)
	need := false
	pet, err := svc.Pet.Create(ctx, staff, model.PetInput{
		Name: "取消测试猫", Species: model.SpeciesCat, Size: model.SizeSmall, Sex: model.SexFemale,
		AgeMonths: 18, Story: "用于验证请求取消后不能继续创建领养申请。",
		AllowApartment: true, AllowChildren: true, AllowOtherPets: true,
		MinAdopterAge: 18, NeedHomeCheck: &need, Publish: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	created, err := svc.App.Apply(canceled, adopter, pet.ID, model.ApplyInput{
		Housing: model.HousingHouse, Experience: model.ExperienceSome,
		Phone: "13800007777", Intro: "请求已经取消，不应继续跨层创建持久化申请。",
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Apply with canceled context returned application=%q error=%v; want context.Canceled", created.ID, err)
	}
	apps, listErr := mem.ListApplications(ctx, model.ApplicationFilter{ApplicantID: adopter.ID})
	if listErr != nil {
		t.Fatal(listErr)
	}
	if len(apps) != 0 {
		t.Fatalf("canceled Apply persisted %d application(s): %+v", len(apps), apps)
	}
}
