(ns handlers.core
  (:require [ys.json :as json]))

;; In-memory state
(def items (atom {}))
(def next-id (atom 0))

(defn handle-health [req]
  {:status 200
   :body (json/dump {:status "ok" :service "gloat-demo-fiber"})})

(defn handle-list-items [req]
  {:status 200
   :body (json/dump {:items (vec (vals @items))})})

(defn handle-get-item [req]
  (let [id (read-string (:id req))
        item (get @items id)]
    (if item
      {:status 200 :body (json/dump item)}
      {:status 404 :body (json/dump {:error "Item not found"})})))

(defn handle-add-item [req]
  (let [data (json/load (:body req))
        id (swap! next-id inc)
        item {"id" id "name" (get data "name") "done" false}]
    (swap! items assoc id item)
    {:status 201
     :body (json/dump item)}))

(defn handle-toggle-item [req]
  (let [id (read-string (:id req))
        item (get @items id)]
    (if item
      (let [toggled (update item "done" not)]
        (swap! items assoc id toggled)
        {:status 200 :body (json/dump toggled)})
      {:status 404 :body (json/dump {:error "Item not found"})})))

(defn handle-delete-item [req]
  (let [id (read-string (:id req))
        item (get @items id)]
    (if item
      (do (swap! items dissoc id)
          {:status 200 :body (json/dump {:deleted id})})
      {:status 404 :body (json/dump {:error "Item not found"})})))
