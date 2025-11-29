"use server";

import { z } from "zod";

const shortenSchema = z.object({
  url: z.string().url("Please enter a valid URL"),
});

export async function shortenUrl(prevState: any, formData: FormData) {
  const url = formData.get("url");

  // 1. Validate Input
  const validatedFields = shortenSchema.safeParse({ url });

  if (!validatedFields.success) {
    return {
      error: validatedFields.error.flatten().fieldErrors.url?.[0] || "Invalid URL",
    };
  }

  // 2. Call Backend API
  try {
    const apiUrl = process.env.NEXT_PUBLIC_API_URL || "http://localhost:4000";
    const apiKey = process.env.API_KEY || "dev-api-key"; // In prod, use server-side env var

    const res = await fetch(`${apiUrl}/api/v1/shorten`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-API-Key": apiKey,
      },
      body: JSON.stringify({ url: validatedFields.data.url }),
    });

    if (!res.ok) {
      const errorData = await res.json();
      return { error: errorData.error || "Failed to shorten URL" };
    }

    const data = await res.json();
    return { success: true, data };
  } catch (error) {
    console.error("Shorten Error:", error);
    return { error: "Something went wrong. Please try again." };
  }
}
