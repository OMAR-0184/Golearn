package controller

import (
	"context"
	"fmt"
	"log"
	models "mongoAPI/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const connectionString = "mongodb+srv://omarabdullah0184_db_user:nu0EvSORaMUMyp23@cluster0.idvsozk.mongodb.net/?appName=Cluster0"
const dbName = "netflix"
const colName = "watchlist"

var collection *mongo.Collection

func init() {
	clientOption := options.Client().ApplyURI(connectionString)

	client, err := mongo.Connect(clientOption)
	if err != nil {
		panic(err)
	}

	fmt.Println("mongodb connected successfully")

	collection = client.Database(dbName).Collection(colName)

	fmt.Println("Collection reference ready")

}

func insetrOneMovie(movie models.Netflix) {
	inserted, err := collection.InsertOne(context.Background(), movie)
	if err != nil {
		log.Fatal(err)
	}
	if inserted != nil {
		fmt.Println("Intserted A value with id", inserted.InsertedID)
	}
}


func updateOneMovie(movieId string){
	id,_ :=primitive.ObjectIDFromHex(movieId)
	filter := bson.M{"_id":id}
	update := bson.M{"$set":bson.M{"wateched":true}}

	result,err :=collection.UpdateOne(context.Background(),filter,update)

	if err != nil {
		log.Panic(err)
	}
	fmt.Println("result is := ",result.UpsertedID)
}
