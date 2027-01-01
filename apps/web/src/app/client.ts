import { createAPI } from "@campusos/api-client/web";
import { httpClient } from "@campusos/http-client";

export const api = createAPI(httpClient());
