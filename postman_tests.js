pm.test("Health Check - Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Health Check - Response has status field", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('status');
    pm.expect(jsonData.status).to.eql('ok');
});

pm.test("Create Subscription - Status code is 201", function () {
    pm.response.to.have.status(201);
});

pm.test("Create Subscription - Response has required fields", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('id');
    pm.expect(jsonData).to.have.property('service_name');
    pm.expect(jsonData).to.have.property('price');
    pm.expect(jsonData).to.have.property('user_id');
    pm.expect(jsonData).to.have.property('start_date');
    pm.expect(jsonData).to.have.property('created_at');
    pm.expect(jsonData).to.have.property('updated_at');
});

pm.test("Create Subscription - Save subscription ID", function () {
    var jsonData = pm.response.json();
    pm.collectionVariables.set("subscription_id", jsonData.id);
    console.log("Saved subscription ID: " + jsonData.id);
});

pm.test("Create Subscription - Response time is less than 2000ms", function () {
    pm.expect(pm.response.responseTime).to.be.below(2000);
});

pm.test("Get All Subscriptions - Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Get All Subscriptions - Response is an array", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.be.an('array');
});

pm.test("Get All Subscriptions - Array is not empty", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.length).to.be.above(0);
});

pm.test("Get Subscription by ID - Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Get Subscription by ID - Response has required fields", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('id');
    pm.expect(jsonData).to.have.property('service_name');
    pm.expect(jsonData).to.have.property('price');
    pm.expect(jsonData).to.have.property('user_id');
    pm.expect(jsonData).to.have.property('start_date');
});

pm.test("Get Subscription by ID - ID matches requested", function () {
    var jsonData = pm.response.json();
    var requestedId = pm.collectionVariables.get("subscription_id");
    pm.expect(jsonData.id.toString()).to.eql(requestedId);
});

pm.test("Update Subscription - Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Update Subscription - Response has updated fields", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('id');
    pm.expect(jsonData).to.have.property('service_name');
    pm.expect(jsonData).to.have.property('price');
    pm.expect(jsonData).to.have.property('updated_at');
});

pm.test("Update Subscription - Price was updated", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.price).to.eql(500);
});

pm.test("Delete Subscription - Status code is 204", function () {
    pm.response.to.have.status(204);
});

pm.test("Delete Subscription - Response body is empty", function () {
    pm.expect(pm.response.text()).to.be.empty;
});

pm.test("Total Cost - Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Total Cost - Response has required fields", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('total_cost');
    pm.expect(jsonData).to.have.property('count');
});

pm.test("Total Cost - Total cost is a number", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.total_cost).to.be.a('number');
    pm.expect(jsonData.total_cost).to.be.at.least(0);
});

pm.test("Total Cost - Count is a number", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.count).to.be.a('number');
    pm.expect(jsonData.count).to.be.at.least(0);
});

pm.test("Invalid Request - Status code is 400", function () {
    pm.response.to.have.status(400);
});

pm.test("Invalid Request - Response has error field", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('error');
});

pm.test("Not Found - Status code is 404", function () {
    pm.response.to.have.status(404);
});

pm.test("Not Found - Response has error field", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData).to.have.property('error');
});

pm.test("Response time is acceptable", function () {
    pm.expect(pm.response.responseTime).to.be.below(5000);
});

pm.test("Response has Content-Type header", function () {
    pm.expect(pm.response.headers.get("Content-Type")).to.include("application/json");
});

pm.test("UUID format validation", function () {
    var jsonData = pm.response.json();
    if (jsonData.user_id) {
        var uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
        pm.expect(jsonData.user_id).to.match(uuidRegex);
    }
});

pm.test("Date format validation", function () {
    var jsonData = pm.response.json();
    if (jsonData.start_date) {
        var dateRegex = /^\d{2}-\d{4}$/;
        pm.expect(jsonData.start_date).to.match(dateRegex);
    }
    if (jsonData.end_date) {
        var dateRegex = /^\d{2}-\d{4}$/;
        pm.expect(jsonData.end_date).to.match(dateRegex);
    }
});

pm.test("Price validation", function () {
    var jsonData = pm.response.json();
    if (jsonData.price) {
        pm.expect(jsonData.price).to.be.a('number');
        pm.expect(jsonData.price).to.be.at.least(1);
    }
});

pm.test("Response size is reasonable", function () {
    pm.expect(pm.response.responseSize).to.be.below(10000);
});

console.log("Response Status: " + pm.response.status);
console.log("Response Time: " + pm.response.responseTime + "ms");
console.log("Response Size: " + pm.response.responseSize + " bytes");

if (pm.response.json()) {
    console.log("Response Body: " + JSON.stringify(pm.response.json(), null, 2));
}